package app

import (
	"testing"

	"github.com/hkdb/aerion/internal/pgp"
)

// TestPickKeyEmail (#517): a key is filed under the account's own address
// when it carries it, else the first identity address it carries; a key
// carrying none of them is rejected; a key with no addresses is accepted.
func TestPickKeyEmail(t *testing.T) {
	multi := &pgp.Key{Email: "amy@x.test", Emails: []string{"amy@x.test", "work@y.test", "zed@x.test"}}
	cases := []struct {
		name       string
		key        *pgp.Key
		account    string
		identities []string
		want       string
		ok         bool
	}{
		{"account address wins", multi, "ZED@x.test", []string{"work@y.test"}, "zed@x.test", true},
		{"identity alias accepted", multi, "other@x.test", []string{"nope@x.test", "Work@y.test"}, "work@y.test", true},
		{"no overlap rejected", multi, "other@x.test", []string{"nope@x.test"}, "", false},
		{"legacy single email", &pgp.Key{Email: "amy@x.test"}, "amy@x.test", nil, "amy@x.test", true},
		{"key without addresses accepted", &pgp.Key{}, "amy@x.test", nil, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := pickKeyEmail(tc.key, tc.account, tc.identities)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("pickKeyEmail = (%q, %v), want (%q, %v)", got, ok, tc.want, tc.ok)
			}
		})
	}
}
