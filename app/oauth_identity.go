package app

import (
	"fmt"
	"strings"
)

// Identity checks for OAuth grants that replace or extend an existing
// account's tokens (security report item 16). Both are pure so the decision
// table is testable without a database or a browser.

// reauthIdentityCheck decides whether tokens from a completed re-authorization
// may be saved onto an existing account. The stable identity (Microsoft
// tid:oid, otherwise the OIDC subject) wins when both sides have one. Google
// then requires the emails to match; a Microsoft account recorded before
// stable IDs existed is accepted (email/UPN is unreliable there) and gets its
// stable ID persisted by the caller so the next check is strict; custom
// providers compare whatever pair is available.
func reauthIdentityCheck(provider, storedStableID, grantedStableID, accountEmail, grantedEmail string) error {
	if storedStableID != "" && grantedStableID != "" {
		if storedStableID != grantedStableID {
			return identityMismatch(accountEmail, grantedEmail)
		}
		return nil
	}

	emailsComparable := accountEmail != "" && grantedEmail != ""
	emailsMatch := emailsComparable && strings.EqualFold(strings.TrimSpace(accountEmail), strings.TrimSpace(grantedEmail))

	switch {
	case strings.HasPrefix(provider, "google"):
		if !emailsComparable {
			return fmt.Errorf("re-authorization refused: could not confirm the signed-in Google account")
		}
		if !emailsMatch {
			return identityMismatch(accountEmail, grantedEmail)
		}
		return nil
	case strings.HasPrefix(provider, "microsoft"):
		// Legacy account without a stored stable ID: email/UPN may legitimately
		// differ from the mailbox address, so the caller persists the granted
		// stable ID and the next re-authorization is checked strictly.
		return nil
	default:
		if emailsComparable && !emailsMatch {
			return identityMismatch(accountEmail, grantedEmail)
		}
		return nil
	}
}

// consentIdentityCheck decides whether an incremental-consent grant belongs to
// the account (or source) it is being attached to. Unlike re-authorization
// there is no legacy carve-out: with neither a stable pair nor a comparable
// email pair the grant is refused.
func consentIdentityCheck(expectedStableID, grantedStableID, expectedEmail, grantedEmail string) error {
	if expectedStableID != "" && grantedStableID != "" {
		if expectedStableID != grantedStableID {
			return fmt.Errorf("incremental consent: granted account does not match the expected account")
		}
		return nil
	}
	if expectedEmail != "" && grantedEmail != "" {
		if !strings.EqualFold(strings.TrimSpace(expectedEmail), strings.TrimSpace(grantedEmail)) {
			return fmt.Errorf("incremental consent: granted account %q does not match expected account %q", grantedEmail, expectedEmail)
		}
		return nil
	}
	return fmt.Errorf("incremental consent: could not confirm the granted account's identity")
}

func identityMismatch(accountEmail, grantedEmail string) error {
	if grantedEmail == "" {
		return fmt.Errorf("re-authorization refused: the signed-in account is not %s", accountEmail)
	}
	return fmt.Errorf("re-authorization refused: signed in as %s but this account is %s", grantedEmail, accountEmail)
}
