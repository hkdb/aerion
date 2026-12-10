package davutil

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// redirectDAVServer 302-redirects /.well-known/dav to /dav/ and answers
// PROPFIND /dav/ with 207. Records every (method, path, depth) it sees.
type redirectDAVServer struct {
	requests []string
	bodies   []string
}

func (h *redirectDAVServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	h.requests = append(h.requests, r.Method+" "+r.URL.Path+" depth="+r.Header.Get("Depth"))
	h.bodies = append(h.bodies, string(body))

	switch r.URL.Path {
	case "/.well-known/dav":
		http.Redirect(w, r, "/dav/", http.StatusFound)
	case "/see-other":
		http.Redirect(w, r, "/dav/", http.StatusSeeOther)
	case "/loop":
		http.Redirect(w, r, "/loop", http.StatusFound)
	case "/dav/":
		if r.Method != "PROPFIND" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusMultiStatus)
		w.Write([]byte(`<?xml version="1.0"?><d:multistatus xmlns:d="DAV:"></d:multistatus>`)) //nolint:errcheck
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func davRequest(t *testing.T, method, url string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(`<?xml version="1.0"?><propfind/>`))
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Depth", "0")
	return req
}

func TestRedirectTransport_ReplaysPropfind(t *testing.T) {
	h := &redirectDAVServer{}
	srv := httptest.NewServer(h)
	defer srv.Close()

	client := NewWebDAVClient(nil, 5*time.Second)
	resp, err := client.Do(davRequest(t, "PROPFIND", srv.URL+"/.well-known/dav"))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMultiStatus {
		t.Fatalf("status = %d, want 207", resp.StatusCode)
	}
	want := []string{
		"PROPFIND /.well-known/dav depth=0",
		"PROPFIND /dav/ depth=0",
	}
	if strings.Join(h.requests, ",") != strings.Join(want, ",") {
		t.Fatalf("server saw %v, want %v", h.requests, want)
	}
	if h.bodies[1] == "" {
		t.Fatal("redirected PROPFIND arrived without its body")
	}
}

func TestRedirectTransport_SeeOtherUntouched(t *testing.T) {
	h := &redirectDAVServer{}
	srv := httptest.NewServer(h)
	defer srv.Close()

	// 303 must keep stdlib semantics (downgrade to GET) — our transport passes
	// it through, the stdlib client follows with GET, /dav/ answers 405.
	client := NewWebDAVClient(nil, 5*time.Second)
	resp, err := client.Do(davRequest(t, "PROPFIND", srv.URL+"/see-other"))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405 (GET downgrade preserved for 303)", resp.StatusCode)
	}
	if !strings.HasPrefix(h.requests[len(h.requests)-1], "GET /dav/") {
		t.Fatalf("expected stdlib GET follow-up, server saw %v", h.requests)
	}
}

// recordingServer counts requests and captures whether any carried
// credentials; used as the redirect *target* that must never be reached.
type recordingServer struct {
	hits int
	auth []string
}

func (h *recordingServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.hits++
	h.auth = append(h.auth, r.Header.Get("Authorization"))
	w.WriteHeader(http.StatusTeapot)
}

// TestRedirect_CrossHostRefused (security report item 13): a redirect to a
// different host is not followed, so the Basic credentials the auth
// transport injects on every hop never reach the other server.
func TestRedirect_CrossHostRefused(t *testing.T) {
	other := &recordingServer{}
	otherSrv := httptest.NewServer(other)
	defer otherSrv.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Different host literal than srv's 127.0.0.1
		http.Redirect(w, r, strings.Replace(otherSrv.URL, "127.0.0.1", "localhost", 1)+"/dav/", http.StatusFound)
	}))
	defer srv.Close()

	client := NewBasicDigestHTTPClient("alice", "secret", 5*time.Second)
	resp, err := client.Do(davRequest(t, "GET", srv.URL+"/dav"))
	if err == nil {
		resp.Body.Close()
		t.Fatalf("cross-host redirect was followed (status %d)", resp.StatusCode)
	}
	if !strings.Contains(err.Error(), "localhost") || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("error should name the refused host: %v", err)
	}
	if other.hits != 0 {
		t.Fatalf("redirect target received %d request(s) with auth %q", other.hits, other.auth)
	}
}

// TestRedirect_DowngradeRefused: an https server redirecting to plain http
// on the same host is refused before any request leaves.
func TestRedirect_DowngradeRefused(t *testing.T) {
	plain := &recordingServer{}
	plainSrv := httptest.NewServer(plain)
	defer plainSrv.Close()
	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plainSrv.URL+"/dav/", http.StatusFound)
	}))
	defer tlsSrv.Close()

	client := NewWebDAVClient(&basicDigestTransport{username: "alice", password: "secret", base: tlsSrv.Client().Transport}, 5*time.Second)
	resp, err := client.Do(davRequest(t, "GET", tlsSrv.URL+"/dav"))
	if err == nil {
		resp.Body.Close()
		t.Fatal("https→http redirect was followed")
	}
	if !strings.Contains(err.Error(), "downgrade") {
		t.Fatalf("error should say downgrade: %v", err)
	}
	if plain.hits != 0 {
		t.Fatalf("plain-http target received %d request(s)", plain.hits)
	}
}

// TestRedirectPolicy_Table: the pure policy — same host and subdomains pass,
// parents, strangers, downgrades and runaway chains are refused.
func TestRedirectPolicy_Table(t *testing.T) {
	mk := func(raw string) *http.Request {
		req, err := http.NewRequest("GET", raw, nil)
		if err != nil {
			t.Fatal(err)
		}
		return req
	}
	cases := []struct {
		name   string
		origin string
		next   string
		hops   int
		ok     bool
	}{
		{"same host", "https://a.example.com/x", "https://a.example.com/y", 1, true},
		{"same host other port", "https://a.example.com/x", "https://a.example.com:8443/y", 1, true},
		{"subdomain", "https://a.example.com/x", "https://dav.a.example.com/y", 1, true},
		{"case-insensitive", "https://A.Example.com/x", "https://DAV.a.example.COM/y", 1, true},
		{"parent domain", "https://a.example.com/x", "https://example.com/y", 1, false},
		{"other domain", "https://a.example.com/x", "https://evil.com/y", 1, false},
		{"suffix without dot", "https://a.example.com/x", "https://nota.example.com/y", 1, false},
		{"https to http", "https://a.example.com/x", "http://a.example.com/y", 1, false},
		{"http to https", "http://a.example.com/x", "https://a.example.com/y", 1, true},
		{"ipv6 same", "http://[::1]:8080/x", "http://[::1]:8080/y", 1, true},
		{"ipv6 suffix trick", "http://[::1]/x", "http://[::1%25.example.com]/y", 1, false},
		{"too many hops", "https://a.example.com/x", "https://a.example.com/y", 10, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			via := make([]*http.Request, 0, tc.hops)
			for i := 0; i < tc.hops; i++ {
				via = append(via, mk(tc.origin))
			}
			err := redirectPolicy(mk(tc.next), via)
			if (err == nil) != tc.ok {
				t.Fatalf("redirectPolicy(%s → %s, %d hops) = %v, want ok=%v", tc.origin, tc.next, tc.hops, err, tc.ok)
			}
		})
	}
}

func TestRedirectTransport_HopLimitTerminates(t *testing.T) {
	h := &redirectDAVServer{}
	srv := httptest.NewServer(h)
	defer srv.Close()

	// /loop 302s to itself forever. Our transport gives up after its hop
	// budget and hands the redirect back; the stdlib client then applies its
	// own (GET-downgrading, also bounded) redirect handling. The request must
	// terminate with an error or response, not hang.
	client := NewWebDAVClient(nil, 5*time.Second)
	resp, err := client.Do(davRequest(t, "PROPFIND", srv.URL+"/loop"))
	if err == nil {
		resp.Body.Close()
	}
}

func TestRedirectTransport_WithDigestAuth(t *testing.T) {
	// Compose redirect + digest: /.well-known/dav 302s to /dav/, which then
	// digest-challenges. The replayed hop must re-enter the auth transport.
	dh := newDigestHandler("", "alice", "secret")
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/dav", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/dav/", http.StatusFound)
	})
	mux.Handle("/dav/", dh)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := NewBasicDigestHTTPClient("alice", "secret", 5*time.Second)
	resp, err := client.Do(davRequest(t, "PROPFIND", srv.URL+"/.well-known/dav"))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 after redirect + digest handshake", resp.StatusCode)
	}
}
