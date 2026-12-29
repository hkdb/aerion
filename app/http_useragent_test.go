package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInstallHTTPUserAgent(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Get("User-Agent"))
	}))
	defer srv.Close()

	orig := http.DefaultTransport
	defer func() { http.DefaultTransport = orig }()
	InstallHTTPUserAgent()

	// A bare client (nil Transport) picks the wrapper up via DefaultTransport.
	resp, err := (&http.Client{}).Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	// An explicit User-Agent is left alone.
	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	req.Header.Set("User-Agent", "custom/1")
	resp, err = (&http.Client{}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	if len(seen) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(seen))
	}
	if !strings.HasPrefix(seen[0], "Aerion/") || seen[0] != httpUserAgent {
		t.Fatalf("expected %q, got %q", httpUserAgent, seen[0])
	}
	if seen[1] != "custom/1" {
		t.Fatalf("expected explicit User-Agent kept, got %q", seen[1])
	}

	// The DAV transport is cloned from the real *http.Transport, which must
	// survive the wrapping.
	if baseHTTPTransport.Clone() == nil {
		t.Fatal("expected a clonable base transport")
	}
}
