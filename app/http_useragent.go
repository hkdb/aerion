package app

import "net/http"

// httpUserAgent identifies Aerion's outbound HTTP traffic (CardDAV, CalDAV,
// OAuth, key lookups). Name and version only, like the IMAP ID response.
// Go's default "Go-http-client/2.0" is on abuse blocklists: Mailfence bans
// the whole client IP on sight of it (#557).
const httpUserAgent = "Aerion/" + Version

// baseHTTPTransport is the process's real *http.Transport, kept so callers
// that need to Clone() a transport (the TOFU-aware DAV transport) still can
// after http.DefaultTransport has been wrapped.
var baseHTTPTransport = http.DefaultTransport.(*http.Transport)

// userAgentTransport sets User-Agent on requests that do not carry one.
type userAgentTransport struct {
	base http.RoundTripper
}

// RoundTrip implements http.RoundTripper. The request is cloned because a
// RoundTripper must not mutate the request it is given.
func (t userAgentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Header.Get("User-Agent") != "" {
		return t.base.RoundTrip(req)
	}
	r := req.Clone(req.Context())
	r.Header.Set("User-Agent", httpUserAgent)
	return t.base.RoundTrip(r)
}

// InstallHTTPUserAgent makes every http.Client that relies on
// http.DefaultTransport send Aerion's User-Agent. Called once from main()
// before either the main window or a detached composer starts.
func InstallHTTPUserAgent() {
	http.DefaultTransport = userAgentTransport{base: baseHTTPTransport}
}
