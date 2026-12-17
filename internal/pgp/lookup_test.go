package pgp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
)

func armorEncode(buf *strings.Builder) (interface {
	Write([]byte) (int, error)
	Close() error
}, error) {
	return armor.Encode(buf, "PGP PUBLIC KEY BLOCK", nil)
}

func armorBundle(t *testing.T, entities ...*openpgp.Entity) string {
	t.Helper()
	var parts []string
	for _, e := range entities {
		a, err := ArmorPublicKey(e)
		if err != nil {
			t.Fatal(err)
		}
		parts = append(parts, a)
	}
	// A multi-key HKP response is one armored block; concatenating blocks
	// is also accepted by ReadArmoredKeyRing's caller here via the first
	// block only, so serialize both entities into one block instead.
	if len(entities) == 1 {
		return parts[0]
	}
	var buf strings.Builder
	w, err := armorEncode(&buf)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entities {
		if err := e.Serialize(w); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// hkpServer serves the same armored body for every lookup, or 404 when body
// is empty.
func hkpServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/pks/lookup") {
			http.NotFound(w, r)
			return
		}
		if body == "" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestLookupHKP_AddressMatch (security report item 12): a key server that
// returns a key for a different address still resolves, but the result says
// the address does not match; a bundle yields the key that carries it.
func TestLookupHKP_AddressMatch(t *testing.T) {
	other := generateTestKeyFor(t, "other@x.test")
	alice := generateTestKeyFor(t, "alice@x.test")

	// Wrong key only → accepted, flagged
	srv := hkpServer(t, armorBundle(t, other))
	armored, match, err := LookupHKP("alice@x.test", []string{srv.URL})
	if err != nil || armored == "" {
		t.Fatalf("LookupHKP(mismatch) = %q, %v", armored, err)
	}
	if match {
		t.Fatal("AddressMatch must be false for a key that does not carry the address")
	}

	// Bundle with the right key second → that key, matched
	srv2 := hkpServer(t, armorBundle(t, other, alice))
	armored, match, err = LookupHKP("alice@x.test", []string{srv2.URL})
	if err != nil || !match {
		t.Fatalf("LookupHKP(bundle) match=%v err=%v", match, err)
	}
	ents, err := ParseArmoredKey(armored)
	if err != nil || KeyFingerprint(ents[0]) != KeyFingerprint(alice) {
		t.Fatalf("bundle lookup returned the wrong key: %v", err)
	}

	// 404 → not found, no error
	srv3 := hkpServer(t, "")
	armored, match, err = LookupHKP("alice@x.test", []string{srv3.URL})
	if err != nil || armored != "" || match {
		t.Fatalf("LookupHKP(404) = %q, %v, %v", armored, match, err)
	}
}
