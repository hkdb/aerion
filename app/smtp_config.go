package app

import (
	"context"
	"fmt"

	"github.com/hkdb/aerion/internal/account"
	"github.com/hkdb/aerion/internal/certificate"
	"github.com/hkdb/aerion/internal/smtp"
)

// getSMTPConfig builds the SMTP client config for an account the same way
// for every sender (message send, read receipts): shared-mailbox parent
// username, separate SMTP credentials, OAuth bearer or password. Read
// receipts used to build their own config with the IMAP credentials
// (security report item 19).
func (ops *composeOps) getSMTPConfig(ctx context.Context, accountID string, acc *account.Account) (smtp.ClientConfig, error) {
	smtpConfig := smtp.DefaultConfig()
	smtpConfig.Host = acc.SMTPHost
	smtpConfig.Port = acc.SMTPPort
	smtpConfig.Security = smtp.SecurityType(acc.SMTPSecurity)
	authMechanism := acc.EffectiveSMTPAuthMechanism()
	smtpConfig.AuthMechanism = string(authMechanism)
	smtpConfig.Username = acc.Username
	// Shared mailboxes authenticate SMTP with the parent account's username
	if acc.SharedMailboxParentID != "" {
		parent, parentErr := ops.accountStore.Get(acc.SharedMailboxParentID)
		if parentErr == nil && parent != nil {
			smtpConfig.Username = parent.Username
		}
	}
	// Separate SMTP credentials override (Generic provider; gated by
	// non-empty SMTPUsername at the model layer). Doesn't apply to OAuth
	// accounts — those keep the bearer-token path below.
	smtpUsesSeparateCreds := acc.SMTPUsername != "" && acc.AuthType != account.AuthOAuth2
	if smtpUsesSeparateCreds {
		smtpConfig.Username = acc.SMTPUsername
	}
	smtpConfig.TLSConfig = certificate.BuildTLSConfig(acc.SMTPHost, ops.certStore)

	// No authentication: the server accepts mail without AUTH, so no
	// credentials or OAuth token need to be fetched.
	if authMechanism == account.AuthMechNone {
		return smtpConfig, nil
	}

	// Handle authentication based on auth type
	switch acc.AuthType {
	case account.AuthOAuth2:
		tokens, tokenErr := ops.getValidOAuthToken(ctx, accountID)
		if tokenErr != nil {
			return smtp.ClientConfig{}, fmt.Errorf("failed to get OAuth token: %w", tokenErr)
		}
		smtpConfig.AuthType = smtp.AuthTypeOAuth2
		smtpConfig.AccessToken = tokens.AccessToken
	default:
		smtpConfig.AuthType = smtp.AuthTypePassword
		if smtpUsesSeparateCreds {
			password, passErr := ops.credStore.GetSMTPPassword(accountID)
			if passErr != nil {
				return smtp.ClientConfig{}, fmt.Errorf("failed to get SMTP password: %w", passErr)
			}
			smtpConfig.Password = password
			break
		}
		password, passErr := ops.credStore.GetPassword(accountID)
		if passErr != nil {
			return smtp.ClientConfig{}, fmt.Errorf("failed to get password: %w", passErr)
		}
		smtpConfig.Password = password
	}

	return smtpConfig, nil
}
