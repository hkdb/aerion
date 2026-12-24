// Package smtp provides SMTP client functionality for Aerion
package smtp

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/hkdb/aerion/internal/logging"
	"github.com/rs/zerolog"
)

// deadlineConn wraps a net.Conn and sets per-read/write deadlines before each
// I/O operation, preventing indefinite blocking on unresponsive servers.
type deadlineConn struct {
	net.Conn
	readTimeout  time.Duration
	writeTimeout time.Duration
}

func (c *deadlineConn) Read(b []byte) (int, error) {
	if c.readTimeout > 0 {
		if err := c.Conn.SetReadDeadline(time.Now().Add(c.readTimeout)); err != nil {
			return 0, err
		}
	}
	return c.Conn.Read(b)
}

func (c *deadlineConn) Write(b []byte) (int, error) {
	if c.writeTimeout > 0 {
		if err := c.Conn.SetWriteDeadline(time.Now().Add(c.writeTimeout)); err != nil {
			return 0, err
		}
	}
	return c.Conn.Write(b)
}

// SecurityType represents the connection security method
type SecurityType string

const (
	SecurityNone     SecurityType = "none"
	SecurityTLS      SecurityType = "tls"
	SecurityStartTLS SecurityType = "starttls"
)

// AuthMechanismNone disables SMTP authentication. Used for servers (such as
// local relays) that accept mail without AUTH.
const AuthMechanismNone = "none"

// ClientConfig holds the configuration for connecting to an SMTP server
type ClientConfig struct {
	Host     string
	Port     int
	Security SecurityType
	Username string
	Password string

	// OAuth2 authentication
	AuthType    AuthType // "password" or "oauth2" (defaults to "password")
	AccessToken string   // OAuth2 access token (when AuthType is "oauth2")

	// AuthMechanism selects the password SASL mechanism: "plain", "login",
	// "none" (skip SMTP authentication entirely), or ""/"auto" (pick from the
	// server's EHLO AUTH advertisement). Ignored for OAuth2 unless "none".
	AuthMechanism string

	// Timeouts
	ConnectTimeout time.Duration
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration

	// TLS config (optional)
	TLSConfig *tls.Config
}

// DefaultConfig returns a ClientConfig with sensible defaults
func DefaultConfig() ClientConfig {
	return ClientConfig{
		Port:           587,
		Security:       SecurityStartTLS,
		ConnectTimeout: 30 * time.Second,
		ReadTimeout:    30 * time.Second,
		WriteTimeout:   30 * time.Second,
	}
}

// Client wraps the net/smtp client with additional functionality
type Client struct {
	config ClientConfig
	client *smtp.Client
	log    zerolog.Logger
}

// NewClient creates a new SMTP client but does not connect
func NewClient(config ClientConfig) *Client {
	return &Client{
		config: config,
		log:    logging.WithComponent("smtp"),
	}
}

// Connect establishes a connection to the SMTP server
func (c *Client) Connect() error {
	addr := net.JoinHostPort(c.config.Host, strconv.Itoa(c.config.Port))

	c.log.Debug().
		Str("host", c.config.Host).
		Int("port", c.config.Port).
		Str("security", string(c.config.Security)).
		Msg("Connecting to SMTP server")

	var conn net.Conn
	var err error

	// Create TLS config if not provided
	tlsConfig := c.config.TLSConfig
	if tlsConfig == nil {
		tlsConfig = &tls.Config{
			ServerName: c.config.Host,
		}
	}

	switch c.config.Security {
	case SecurityTLS:
		// Connect with TLS directly (port 465).
		// Wrap with deadlineConn BEFORE TLS so tls.Conn is the outer layer.
		// net/smtp checks for *tls.Conn to set serverInfo.TLS — if deadlineConn
		// wraps the outside, PlainAuth sees "unencrypted connection" and refuses.
		dialer := &net.Dialer{Timeout: c.config.ConnectTimeout}
		rawConn, dialErr := dialer.Dial("tcp", addr)
		if dialErr != nil {
			return fmt.Errorf("failed to connect: %w", dialErr)
		}
		wrappedConn := &deadlineConn{
			Conn:         rawConn,
			readTimeout:  c.config.ReadTimeout,
			writeTimeout: c.config.WriteTimeout,
		}
		tlsConn := tls.Client(wrappedConn, tlsConfig)
		if hsErr := tlsConn.Handshake(); hsErr != nil {
			tlsConn.Close()
			return fmt.Errorf("TLS handshake failed: %w", hsErr)
		}
		conn = tlsConn

	case SecurityStartTLS, SecurityNone:
		// Connect plain first, wrap with deadline
		dialer := &net.Dialer{Timeout: c.config.ConnectTimeout}
		rawConn, dialErr := dialer.Dial("tcp", addr)
		if dialErr != nil {
			return fmt.Errorf("failed to connect: %w", dialErr)
		}
		conn = &deadlineConn{
			Conn:         rawConn,
			readTimeout:  c.config.ReadTimeout,
			writeTimeout: c.config.WriteTimeout,
		}
	}

	// Create SMTP client
	c.client, err = smtp.NewClient(conn, c.config.Host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to create SMTP client: %w", err)
	}

	// Upgrade to TLS if using STARTTLS. Fail closed when the server does not
	// offer it: an active attacker strips STARTTLS from EHLO to capture the
	// credentials and the message, so "not offered" must never degrade to
	// plaintext. Users who really want an unencrypted relay set Security=None.
	if c.config.Security == SecurityStartTLS {
		ok, _ := c.client.Extension("STARTTLS")
		if !ok {
			c.client.Close()
			return fmt.Errorf("server did not offer STARTTLS; refusing to continue in plaintext (set security to None to allow an unencrypted connection)")
		}
		if err := c.client.StartTLS(tlsConfig); err != nil {
			c.client.Close()
			return fmt.Errorf("failed to upgrade to TLS: %w", err)
		}
		c.log.Debug().Msg("Upgraded connection to TLS via STARTTLS")
	}

	c.log.Info().
		Str("host", c.config.Host).
		Msg("Connected to SMTP server")

	return nil
}

// Login authenticates with the SMTP server
func (c *Client) Login() error {
	if c.client == nil {
		return fmt.Errorf("not connected")
	}

	// No authentication: the server accepts mail without AUTH. Skip the
	// credential/transport checks and the EHLO AUTH advertisement requirement.
	if strings.EqualFold(c.config.AuthMechanism, AuthMechanismNone) {
		c.log.Info().Msg("SMTP authentication disabled for this account")
		return nil
	}

	// Determine auth type (default to password)
	authType := c.config.AuthType
	if authType == "" {
		authType = AuthTypePassword
	}

	c.log.Debug().
		Str("username", c.config.Username).
		Str("authType", string(authType)).
		Msg("Authenticating")

	// Never put credentials or a bearer token on an unencrypted connection
	// unless the account was explicitly configured for one. Go's PlainAuth
	// has this check built in; LOGIN and XOAUTH2 do not, so enforce it here
	// for every mechanism.
	if c.config.Security != SecurityNone {
		if _, isTLS := c.client.TLSConnectionState(); !isTLS {
			return fmt.Errorf("refusing to authenticate over an unencrypted connection")
		}
	}

	// Check available auth mechanisms
	if ok, mechanisms := c.client.Extension("AUTH"); !ok {
		return fmt.Errorf("server does not support authentication")
	} else {
		c.log.Debug().Str("mechanisms", mechanisms).Msg("Available auth mechanisms")
	}

	var err error
	switch authType {
	case AuthTypeOAuth2:
		err = c.loginOAuth2()
	default:
		err = c.loginPassword()
	}

	if err != nil {
		return err
	}

	c.log.Info().
		Str("username", c.config.Username).
		Msg("Authenticated successfully")

	return nil
}

// loginPassword authenticates using password (PLAIN or LOGIN mechanism). A
// configured AuthMechanism forces that mechanism; otherwise the choice honors
// the server's EHLO AUTH advertisement. Some servers (e.g. advertising only
// "GSSAPI NTLM LOGIN") drop the connection on a rejected AUTH PLAIN, which
// would make a post-failure LOGIN fallback hit a closed socket (#355).
func (c *Client) loginPassword() error {
	switch strings.ToLower(c.config.AuthMechanism) {
	case "plain":
		return c.authPlain()
	case "login":
		return c.authLogin()
	}

	_, mechanisms := c.client.Extension("AUTH")
	if !mechanismAdvertised(mechanisms, "PLAIN") && mechanismAdvertised(mechanisms, "LOGIN") {
		c.log.Info().Msg("PLAIN not advertised, using LOGIN")
		return c.authLogin()
	}

	// PLAIN advertised — or neither PLAIN nor LOGIN advertised (best-effort for
	// servers with broken advertisements): try PLAIN first, fall back to LOGIN.
	if err := c.authPlain(); err != nil {
		c.log.Info().Msg("PLAIN auth failed, trying LOGIN")
		return c.authLogin()
	}
	return nil
}

// authPlain authenticates with the PLAIN mechanism.
func (c *Client) authPlain() error {
	auth := smtp.PlainAuth("", c.config.Username, c.config.Password, c.config.Host)
	if err := c.client.Auth(auth); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}
	return nil
}

// authLogin authenticates with the LOGIN mechanism.
func (c *Client) authLogin() error {
	auth := LoginAuth(c.config.Username, c.config.Password)
	if err := c.client.Auth(auth); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}
	return nil
}

// mechanismAdvertised reports whether name appears in the space-separated EHLO
// AUTH parameter list (case-insensitive).
func mechanismAdvertised(mechanisms, name string) bool {
	for _, m := range strings.Fields(mechanisms) {
		if strings.EqualFold(m, name) {
			return true
		}
	}
	return false
}

// loginOAuth2 authenticates using OAuth2 XOAUTH2 mechanism
func (c *Client) loginOAuth2() error {
	if c.config.AccessToken == "" {
		return fmt.Errorf("OAuth2 authentication requires an access token")
	}

	c.log.Debug().Msg("Authenticating with XOAUTH2")

	auth := XOAuth2Auth(c.config.Username, c.config.AccessToken)
	if err := c.client.Auth(auth); err != nil {
		return fmt.Errorf("XOAUTH2 authentication failed: %w", err)
	}

	return nil
}

// Close closes the connection to the SMTP server
func (c *Client) Close() error {
	if c.client == nil {
		return nil
	}

	c.log.Debug().Msg("Closing SMTP connection")

	// Send QUIT command
	if err := c.client.Quit(); err != nil {
		c.log.Warn().Err(err).Msg("QUIT failed, closing anyway")
		return c.client.Close()
	}

	return nil
}

// SendMail sends an email message
func (c *Client) SendMail(from string, to []string, msg []byte) error {
	if c.client == nil {
		return fmt.Errorf("not connected")
	}

	c.log.Info().
		Str("from", from).
		Strs("to", to).
		Int("size", len(msg)).
		Msg("Sending message")

	// Set the sender
	if err := c.client.Mail(from); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	// Set recipients
	for _, recipient := range to {
		if err := c.client.Rcpt(recipient); err != nil {
			return fmt.Errorf("failed to add recipient %s: %w", recipient, err)
		}
	}

	// Send the message body
	w, err := c.client.Data()
	if err != nil {
		return fmt.Errorf("failed to start data transfer: %w", err)
	}

	if _, err := io.Copy(w, bytes.NewReader(msg)); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("failed to complete message: %w", err)
	}

	c.log.Info().
		Str("from", from).
		Int("recipients", len(to)).
		Msg("Message sent successfully")

	return nil
}

// Reset resets the SMTP session, allowing a new message to be sent
func (c *Client) Reset() error {
	if c.client == nil {
		return fmt.Errorf("not connected")
	}

	return c.client.Reset()
}

// loginAuth implements smtp.Auth for the LOGIN mechanism
type loginAuth struct {
	username string
	password string
}

// LoginAuth returns an Auth that implements the LOGIN authentication mechanism.
// Unlike net/smtp's PlainAuth it does not inspect server.TLS itself; Login
// refuses unencrypted connections before any mechanism runs.
func LoginAuth(username, password string) smtp.Auth {
	return &loginAuth{username, password}
}

func (a *loginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", nil, nil
}

func (a *loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}

	prompt := strings.ToLower(string(fromServer))
	switch {
	case strings.Contains(prompt, "username"):
		return []byte(a.username), nil
	case strings.Contains(prompt, "password"):
		return []byte(a.password), nil
	default:
		return nil, fmt.Errorf("unknown prompt: %s", fromServer)
	}
}
