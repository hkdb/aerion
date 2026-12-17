package davutil

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// redirectTransport preserves the request method across same-host redirects
// for the read-only DAV discovery/query methods. Go's net/http downgrades any
// method to GET on 301/302/303 responses, so a server redirecting
// `.well-known/caldav` → `/dav/` never sees the follow-up PROPFIND and
// discovery dead-ends on a non-207 response (#363). Scope is deliberately
// narrow: only PROPFIND and REPORT are replayed, only to the same scheme+host
// (no credential leakage), with a bounded hop count. Everything else — other
// methods, 303 (spec-mandated GET), cross-host Locations — passes through
// untouched so stdlib redirect semantics stay byte-identical for existing
// flows.
type redirectTransport struct {
	base http.RoundTripper
}

const redirectMaxHops = 5

// stdlibRedirectLimit mirrors net/http's default of 10 followed redirects.
const stdlibRedirectLimit = 10

// redirectPolicy is the http.Client CheckRedirect for every davutil client.
// The auth transports inject Basic/Digest/Bearer credentials on every round
// trip, below the client's redirect handling, so Go's own rule of dropping
// Authorization on cross-domain redirects never applies here. This policy
// enforces the equivalent: a redirect may only be followed to the original
// host or one of its subdomains, and never from https down to http. Anything
// else fails with an error naming the target, so discovery and sync report
// it instead of silently sending the password elsewhere (security report
// item 13).
func redirectPolicy(req *http.Request, via []*http.Request) error {
	if len(via) >= stdlibRedirectLimit {
		return errors.New("stopped after 10 redirects")
	}
	origin := via[0].URL
	if origin.Scheme == "https" && req.URL.Scheme != "https" {
		return fmt.Errorf("redirect to %s://%s refused: would downgrade from https", req.URL.Scheme, req.URL.Host)
	}
	if !isDomainOrSubdomain(req.URL.Hostname(), origin.Hostname()) {
		return fmt.Errorf("redirect to %s://%s refused: credentials are only sent to %s and its subdomains",
			req.URL.Scheme, req.URL.Host, origin.Hostname())
	}
	return nil
}

// isDomainOrSubdomain reports whether sub equals parent or ends in
// "."+parent (case-insensitive). An IPv6 literal never matches by suffix.
func isDomainOrSubdomain(sub, parent string) bool {
	sub, parent = strings.ToLower(sub), strings.ToLower(parent)
	if sub == parent {
		return true
	}
	if strings.ContainsAny(sub, ":%") {
		return false
	}
	return strings.HasSuffix(sub, "."+parent)
}

func methodPreservesRedirect(method string) bool {
	switch method {
	case "PROPFIND", "REPORT":
		return true
	}
	return false
}

func statusPreservesRedirect(code int) bool {
	switch code {
	case http.StatusMovedPermanently, http.StatusFound,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	}
	return false
}

// RoundTrip implements http.RoundTripper.
func (t *redirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.base
	if base == nil {
		base = defaultBaseTransport()
	}
	if !methodPreservesRedirect(req.Method) {
		return base.RoundTrip(req)
	}

	current := req
	for hop := 0; hop < redirectMaxHops; hop++ {
		resp, err := base.RoundTrip(current)
		if err != nil {
			return resp, err
		}
		if !statusPreservesRedirect(resp.StatusCode) {
			return resp, nil
		}
		location, err := resp.Location()
		if err != nil {
			return resp, nil
		}
		if location.Scheme != current.URL.Scheme || location.Host != current.URL.Host {
			// Cross-host (or scheme-changing) redirect — hand it back so the
			// stdlib client applies its usual semantics.
			return resp, nil
		}
		// A consumed body must be replayable for the next hop.
		if current.Body != nil && current.GetBody == nil {
			return resp, nil
		}

		io.Copy(io.Discard, resp.Body) //nolint:errcheck // best-effort drain for connection reuse
		resp.Body.Close()

		next := current.Clone(current.Context())
		next.URL = location
		next.Host = ""
		if current.GetBody != nil {
			body, bodyErr := current.GetBody()
			if bodyErr != nil {
				return nil, bodyErr
			}
			next.Body = body
			next.GetBody = current.GetBody
		}
		current = next
	}

	// Hop limit exhausted — issue the final request and return whatever comes
	// back (a persistent redirect loop surfaces as the redirect response).
	return base.RoundTrip(current)
}
