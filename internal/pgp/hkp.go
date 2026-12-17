package pgp

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp"
)

// DefaultHKPServers is the code fallback used only when the key-server
// table is empty. keys.openpgp.org verifies the address before publishing a
// user ID, so a key it returns for an address belongs to that address.
var DefaultHKPServers = []string{
	"https://keys.openpgp.org",
}

// LookupHKP queries HKP key servers sequentially for the given email address.
// Returns the ASCII-armored public key if found, or empty string + nil error
// if not found. addressMatch reports whether the returned key carries the
// requested address in one of its user IDs; SKS-style servers match by
// substring and verify nothing, so a key for a different address can come
// back. If servers is empty, DefaultHKPServers are used.
func LookupHKP(email string, servers []string) (armored string, addressMatch bool, err error) {
	if !strings.Contains(email, "@") {
		return "", false, fmt.Errorf("invalid email address: %s", email)
	}

	if len(servers) == 0 {
		servers = DefaultHKPServers
	}

	client := &http.Client{Timeout: 5 * time.Second}

	for _, server := range servers {
		armored, match, err := fetchHKP(client, server, email)
		if err != nil {
			continue
		}
		if armored != "" {
			return armored, match, nil
		}
	}

	return "", false, nil
}

// fetchHKP performs a single HKP lookup against one server.
// Returns empty string + nil error for HTTP 404 (key not found).
func fetchHKP(client *http.Client, serverURL, email string) (string, bool, error) {
	u := fmt.Sprintf("%s/pks/lookup?op=get&search=%s&options=mr",
		strings.TrimRight(serverURL, "/"),
		url.QueryEscape(email),
	)

	resp, err := client.Get(u)
	if err != nil {
		return "", false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", false, nil
	}
	if resp.StatusCode != http.StatusOK {
		return "", false, fmt.Errorf("HTTP %d from %s", resp.StatusCode, serverURL)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024)) // 1MB limit
	if err != nil {
		return "", false, err
	}

	if len(data) == 0 {
		return "", false, nil
	}

	// Validate that the response contains a parseable PGP key
	entities, err := ParseArmoredKey(string(data))
	if err != nil {
		return "", false, fmt.Errorf("failed to parse HKP response from %s: %w", serverURL, err)
	}

	if len(entities) == 0 {
		return "", false, nil
	}

	return pickEntityForEmail(entities, email)
}

// pickEntityForEmail armors the entity whose user IDs carry email; when none
// does it falls back to the first entity and reports no address match.
func pickEntityForEmail(entities openpgp.EntityList, email string) (string, bool, error) {
	if entity := EntityForEmail(entities, email); entity != nil {
		armored, err := ArmorPublicKey(entity)
		return armored, err == nil, err
	}
	armored, err := ArmorPublicKey(entities[0])
	return armored, false, err
}
