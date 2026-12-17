package app

import "testing"

// TestReauthIdentityCheck (security report item 16): re-authorization is
// refused when the signed-in account is not the one being refreshed.
func TestReauthIdentityCheck(t *testing.T) {
	cases := []struct {
		name                                string
		provider, stored, granted, acc, got string
		ok                                  bool
	}{
		{"stable match wins", "microsoft", "t:o", "t:o", "a@x", "other@x", true},
		{"stable mismatch refused", "microsoft", "t:o", "t:p", "a@x", "a@x", false},
		{"google same email", "google", "", "sub1", "A@x.test", "a@x.test", true},
		{"google other account", "google", "", "sub2", "a@x.test", "b@x.test", false},
		{"google no email at all", "google", "", "", "a@x.test", "", false},
		{"google stable pair later", "google", "sub1", "sub1", "a@x.test", "renamed@x.test", true},
		{"microsoft legacy accepted", "microsoft", "", "t:o", "a@x", "upn@x", true},
		{"custom emails differ", "custom", "", "", "a@x", "b@x", false},
		{"custom nothing comparable", "custom", "", "", "", "", true},
		{"custom stable mismatch", "custom", "s1", "s2", "", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := reauthIdentityCheck(tc.provider, tc.stored, tc.granted, tc.acc, tc.got)
			if (err == nil) != tc.ok {
				t.Fatalf("reauthIdentityCheck = %v, want ok=%v", err, tc.ok)
			}
		})
	}
}

// TestConsentIdentityCheck: incremental consent needs a positive identity
// match — a missing claim no longer passes.
func TestConsentIdentityCheck(t *testing.T) {
	cases := []struct {
		name                                     string
		expStable, gotStable, expEmail, gotEmail string
		ok                                       bool
	}{
		{"stable match", "t:o", "t:o", "", "", true},
		{"stable mismatch", "t:o", "t:p", "a@x", "a@x", false},
		{"email match case-insensitive", "", "sub", "A@x", "a@x", true},
		{"email mismatch", "", "", "a@x", "b@x", false},
		{"empty granted email refused", "", "", "a@x", "", false},
		{"empty expected email refused", "", "", "", "a@x", false},
		{"nothing refused", "", "", "", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := consentIdentityCheck(tc.expStable, tc.gotStable, tc.expEmail, tc.gotEmail)
			if (err == nil) != tc.ok {
				t.Fatalf("consentIdentityCheck = %v, want ok=%v", err, tc.ok)
			}
		})
	}
}
