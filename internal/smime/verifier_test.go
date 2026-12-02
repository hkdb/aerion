package smime

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/hkdb/aerion/internal/database"
	"github.com/rs/zerolog"
	"go.mozilla.org/pkcs7"
)

type testCert struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

type certOpts struct {
	email    string
	cn       string
	isCA     bool
	ekus     []x509.ExtKeyUsage
	notAfter time.Time
	parent   *testCert // nil → self-signed
}

var serial int64 = 1

func makeCert(t *testing.T, o certOpts) *testCert {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	serial++
	notAfter := o.notAfter
	if notAfter.IsZero() {
		notAfter = time.Now().Add(24 * time.Hour)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(serial),
		Subject:               pkix.Name{CommonName: o.cn},
		NotBefore:             time.Now().Add(-48 * time.Hour),
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           o.ekus,
		BasicConstraintsValid: true,
		IsCA:                  o.isCA,
	}
	if o.isCA {
		tmpl.KeyUsage |= x509.KeyUsageCertSign
	}
	if o.email != "" {
		tmpl.EmailAddresses = []string{o.email}
	}
	parentCert, parentKey := tmpl, key
	if o.parent != nil {
		parentCert, parentKey = o.parent.cert, o.parent.key
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, parentCert, &key.PublicKey, parentKey)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return &testCert{cert: cert, key: key}
}

// signDetached builds a detached CMS signature over content with the given
// signer and chain, plus any extra certificates to embed, and returns the
// parsed PKCS7 with Content set — what verifyMultipartSigned hands to
// verifyPKCS7.
func signDetached(t *testing.T, content []byte, signer *testCert, chain []*x509.Certificate, extra ...*x509.Certificate) *pkcs7.PKCS7 {
	t.Helper()
	sd, err := pkcs7.NewSignedData(content)
	if err != nil {
		t.Fatal(err)
	}
	sd.SetDigestAlgorithm(pkcs7.OIDDigestAlgorithmSHA256)
	if err := sd.AddSignerChain(signer.cert, signer.key, chain, pkcs7.SignerInfoConfig{}); err != nil {
		t.Fatal(err)
	}
	for _, c := range extra {
		sd.AddCertificate(c)
	}
	sd.Detach()
	der, err := sd.Finish()
	if err != nil {
		t.Fatal(err)
	}
	p7, err := pkcs7.Parse(der)
	if err != nil {
		t.Fatal(err)
	}
	p7.Content = content
	return p7
}

func newTestVerifier(t *testing.T, roots ...*x509.Certificate) *Verifier {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("database.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	pool := x509.NewCertPool()
	for _, r := range roots {
		pool.AddCert(r)
	}
	v := NewVerifier(NewStore(db.DB, zerolog.Nop()), zerolog.Nop())
	v.roots = pool
	return v
}

func cachedCount(t *testing.T, v *Verifier, email string) int {
	t.Helper()
	certs, err := v.store.GetSenderCerts(email)
	if err != nil {
		t.Fatalf("GetSenderCerts: %v", err)
	}
	return len(certs)
}

var emailEKU = []x509.ExtKeyUsage{x509.ExtKeyUsageEmailProtection}

func TestVerifyPKCS7_TrustedChain(t *testing.T) {
	ca := makeCert(t, certOpts{cn: "Test CA", isCA: true})
	leaf := makeCert(t, certOpts{email: "alice@example.com", cn: "Alice", ekus: emailEKU, parent: ca})
	content := []byte("hello")

	v := newTestVerifier(t, ca.cert)
	res := v.verifyPKCS7(signDetached(t, content, leaf, []*x509.Certificate{ca.cert}))
	if res.Status != StatusSigned {
		t.Fatalf("status %q (%s), want signed", res.Status, res.ErrorMessage)
	}
	if res.SignerEmail != "alice@example.com" || res.SignerName != "Alice" {
		t.Errorf("signer %q / %q", res.SignerEmail, res.SignerName)
	}
	if n := cachedCount(t, v, "alice@example.com"); n != 1 {
		t.Errorf("cached %d certs, want 1", n)
	}
}

func TestVerifyPKCS7_UntrustedChainNotCached(t *testing.T) {
	ca := makeCert(t, certOpts{cn: "Attacker CA", isCA: true})
	leaf := makeCert(t, certOpts{email: "ceo@example.com", cn: "CEO", ekus: emailEKU, parent: ca})

	v := newTestVerifier(t) // empty roots
	res := v.verifyPKCS7(signDetached(t, []byte("pay me"), leaf, []*x509.Certificate{ca.cert}))
	if res.Status != StatusUnknownSigner {
		t.Fatalf("status %q, want unknown_signer", res.Status)
	}
	if res.SignerEmail != "ceo@example.com" {
		t.Errorf("signer email %q", res.SignerEmail)
	}
	if n := cachedCount(t, v, "ceo@example.com"); n != 0 {
		t.Errorf("untrusted cert was cached (%d rows)", n)
	}
}

func TestVerifyPKCS7_DecoyCertIgnored(t *testing.T) {
	// Attacker signs with their own leaf but also embeds the real CEO's
	// trusted certificate. Identity must come from the signer, and nothing
	// may be cached.
	realCA := makeCert(t, certOpts{cn: "Real CA", isCA: true})
	realCEO := makeCert(t, certOpts{email: "ceo@example.com", cn: "Real CEO", ekus: emailEKU, parent: realCA})
	attackerCA := makeCert(t, certOpts{cn: "Attacker CA", isCA: true})
	attacker := makeCert(t, certOpts{email: "attacker@evil.test", cn: "Mallory", ekus: emailEKU, parent: attackerCA})

	v := newTestVerifier(t, realCA.cert)
	// Embed the decoy first so a "first cert with email" scan would pick it.
	p7 := signDetached(t, []byte("wire the money"), attacker, []*x509.Certificate{attackerCA.cert}, realCEO.cert)
	res := v.verifyPKCS7(p7)
	if res.Status != StatusUnknownSigner {
		t.Fatalf("status %q, want unknown_signer", res.Status)
	}
	if res.SignerEmail != "attacker@evil.test" {
		t.Errorf("signer email %q, want the actual signer", res.SignerEmail)
	}
	if n := cachedCount(t, v, "ceo@example.com") + cachedCount(t, v, "attacker@evil.test"); n != 0 {
		t.Errorf("%d certs cached, want 0", n)
	}
}

func TestVerifyPKCS7_SelfSigned(t *testing.T) {
	leaf := makeCert(t, certOpts{email: "bob@example.com", cn: "Bob", ekus: emailEKU})
	v := newTestVerifier(t)
	res := v.verifyPKCS7(signDetached(t, []byte("x"), leaf, nil))
	if res.Status != StatusSelfSigned {
		t.Fatalf("status %q, want self_signed", res.Status)
	}
	if n := cachedCount(t, v, "bob@example.com"); n != 0 {
		t.Errorf("self-signed cert was cached")
	}
}

func TestVerifyPKCS7_Expired(t *testing.T) {
	ca := makeCert(t, certOpts{cn: "Test CA", isCA: true})
	leaf := makeCert(t, certOpts{
		email: "old@example.com", cn: "Old", ekus: emailEKU, parent: ca,
		notAfter: time.Now().Add(-time.Hour),
	})
	v := newTestVerifier(t, ca.cert)
	// Signing time attribute is "now", outside the cert's validity, so the
	// signature itself is rejected by pkcs7 before any chain check. Either
	// outcome must leave the cache empty; the status must not be "signed".
	res := v.verifyPKCS7(signDetached(t, []byte("x"), leaf, []*x509.Certificate{ca.cert}))
	if res.Status == StatusSigned {
		t.Fatalf("expired cert reported as signed")
	}
	if n := cachedCount(t, v, "old@example.com"); n != 0 {
		t.Errorf("expired cert was cached")
	}
}

func TestVerifyPKCS7_Tampered(t *testing.T) {
	ca := makeCert(t, certOpts{cn: "Test CA", isCA: true})
	leaf := makeCert(t, certOpts{email: "alice@example.com", cn: "Alice", ekus: emailEKU, parent: ca})
	v := newTestVerifier(t, ca.cert)
	p7 := signDetached(t, []byte("original"), leaf, []*x509.Certificate{ca.cert})
	p7.Content = []byte("tampered")
	res := v.verifyPKCS7(p7)
	if res.Status != StatusInvalid {
		t.Fatalf("status %q, want invalid", res.Status)
	}
	if n := cachedCount(t, v, "alice@example.com"); n != 0 {
		t.Errorf("cert cached on invalid signature")
	}
}

func TestVerifyPKCS7_WrongEKU(t *testing.T) {
	ca := makeCert(t, certOpts{cn: "Test CA", isCA: true})
	leaf := makeCert(t, certOpts{
		email: "web@example.com", cn: "Web", parent: ca,
		ekus: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	})
	v := newTestVerifier(t, ca.cert)
	res := v.verifyPKCS7(signDetached(t, []byte("x"), leaf, []*x509.Certificate{ca.cert}))
	if res.Status != StatusUnknownSigner {
		t.Fatalf("status %q, want unknown_signer", res.Status)
	}
	if n := cachedCount(t, v, "web@example.com"); n != 0 {
		t.Errorf("server-auth cert was cached")
	}
}

func TestVerifyPKCS7_NoEKUAccepted(t *testing.T) {
	ca := makeCert(t, certOpts{cn: "Test CA", isCA: true})
	leaf := makeCert(t, certOpts{email: "plain@example.com", cn: "Plain", parent: ca})
	v := newTestVerifier(t, ca.cert)
	res := v.verifyPKCS7(signDetached(t, []byte("x"), leaf, []*x509.Certificate{ca.cert}))
	if res.Status != StatusSigned {
		t.Fatalf("status %q (%s), want signed", res.Status, res.ErrorMessage)
	}
}

func TestVerifyPKCS7_TwoSigners(t *testing.T) {
	ca := makeCert(t, certOpts{cn: "Test CA", isCA: true})
	a := makeCert(t, certOpts{email: "a@example.com", cn: "A", ekus: emailEKU, parent: ca})
	b := makeCert(t, certOpts{email: "b@example.com", cn: "B", ekus: emailEKU, parent: ca})
	content := []byte("x")
	sd, err := pkcs7.NewSignedData(content)
	if err != nil {
		t.Fatal(err)
	}
	sd.SetDigestAlgorithm(pkcs7.OIDDigestAlgorithmSHA256)
	for _, s := range []*testCert{a, b} {
		if err := sd.AddSignerChain(s.cert, s.key, []*x509.Certificate{ca.cert}, pkcs7.SignerInfoConfig{}); err != nil {
			t.Fatal(err)
		}
	}
	sd.Detach()
	der, err := sd.Finish()
	if err != nil {
		t.Fatal(err)
	}
	p7, err := pkcs7.Parse(der)
	if err != nil {
		t.Fatal(err)
	}
	p7.Content = content

	v := newTestVerifier(t, ca.cert)
	if res := v.verifyPKCS7(p7); res.Status != StatusInvalid {
		t.Fatalf("status %q, want invalid for two signers", res.Status)
	}
}
