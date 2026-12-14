package smime

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"math/big"
	"sync"
	"testing"
	"time"

	"go.mozilla.org/pkcs7"
)

// makeRSACert returns a self-signed RSA certificate usable as a CMS key
// transport recipient (the ECDSA helper in verifier_test.go cannot be).
func makeRSACert(t *testing.T) (*x509.Certificate, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:   big.NewInt(time.Now().UnixNano()),
		Subject:        pkix.Name{CommonName: "cms-recipient"},
		NotBefore:      time.Now().Add(-time.Hour),
		NotAfter:       time.Now().Add(time.Hour),
		KeyUsage:       x509.KeyUsageKeyEncipherment,
		EmailAddresses: []string{"self@example.test"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert, key
}

// envelopedCipherOID digs the content-encryption algorithm OID out of DER
// EnvelopedData without relying on library internals.
func envelopedCipherOID(t *testing.T, der []byte) asn1.ObjectIdentifier {
	t.Helper()
	var ci struct {
		ContentType asn1.ObjectIdentifier
		Content     asn1.RawValue `asn1:"explicit,tag:0"`
	}
	if _, err := asn1.Unmarshal(der, &ci); err != nil {
		t.Fatalf("contentInfo: %v", err)
	}
	var ed struct {
		Version              int
		RecipientInfos       asn1.RawValue `asn1:"set"`
		EncryptedContentInfo struct {
			ContentType                asn1.ObjectIdentifier
			ContentEncryptionAlgorithm pkix.AlgorithmIdentifier
			EncryptedContent           asn1.RawValue `asn1:"tag:0,optional"`
		}
	}
	if _, err := asn1.Unmarshal(ci.Content.Bytes, &ed); err != nil {
		t.Fatalf("envelopedData: %v", err)
	}
	return ed.EncryptedContentInfo.ContentEncryptionAlgorithm.Algorithm
}

func decryptCMS(t *testing.T, der []byte, cert *x509.Certificate, key *rsa.PrivateKey) ([]byte, error) {
	t.Helper()
	p7, err := pkcs7.Parse(der)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return p7.Decrypt(cert, key)
}

// TestEncryptCMS_RoundTrip: both ciphers encrypt to the recipient and carry
// the OID they were asked for (security report item 21).
func TestEncryptCMS_RoundTrip(t *testing.T) {
	cert, key := makeRSACert(t)
	plain := []byte("draft body " + time.Now().String())
	cases := []struct {
		name string
		alg  int
		oid  asn1.ObjectIdentifier
	}{
		{"local draft GCM", localDraftCipher, pkcs7.OIDEncryptionAlgorithmAES256GCM},
		{"mail CBC", mailCipher, pkcs7.OIDEncryptionAlgorithmAES256CBC},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			der, err := encryptCMS(plain, []*x509.Certificate{cert}, tc.alg)
			if err != nil {
				t.Fatalf("encrypt: %v", err)
			}
			if got := envelopedCipherOID(t, der); !got.Equal(tc.oid) {
				t.Fatalf("cipher OID = %v, want %v", got, tc.oid)
			}
			out, err := decryptCMS(t, der, cert, key)
			if err != nil {
				t.Fatalf("decrypt: %v", err)
			}
			if !bytes.Equal(out, plain) {
				t.Fatalf("plaintext mismatch")
			}
		})
	}
}

// TestEncryptCMS_Tamper: a flipped ciphertext byte is caught by GCM and not
// by CBC — the gap this item closes for locally stored drafts.
func TestEncryptCMS_Tamper(t *testing.T) {
	cert, key := makeRSACert(t)
	plain := bytes.Repeat([]byte("integrity matters. "), 20)

	flipLast := func(der []byte) []byte {
		// The encrypted content is the last element of the structure; flipping
		// a byte near the end of the DER lands inside the ciphertext.
		mod := append([]byte(nil), der...)
		mod[len(mod)-5] ^= 0x01
		return mod
	}

	gcm, err := encryptCMS(plain, []*x509.Certificate{cert}, localDraftCipher)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decryptCMS(t, flipLast(gcm), cert, key); err == nil {
		t.Fatal("GCM accepted tampered ciphertext")
	}

	cbc, err := encryptCMS(plain, []*x509.Certificate{cert}, mailCipher)
	if err != nil {
		t.Fatal(err)
	}
	out, err := decryptCMS(t, flipLast(cbc), cert, key)
	if err == nil && bytes.Equal(out, plain) {
		t.Fatal("CBC tamper had no effect on plaintext; test setup is wrong")
	}
	// CBC may or may not error (padding) — the point is it cannot be relied
	// on to detect the change, which is why drafts moved to GCM.
}

// TestEncryptCMS_Concurrent: interleaved callers asking for different
// ciphers each get the cipher they asked for (run with -race).
func TestEncryptCMS_Concurrent(t *testing.T) {
	cert, key := makeRSACert(t)
	const n = 16
	type result struct {
		alg int
		der []byte
		err error
	}
	results := make([]result, 2*n)
	var wg sync.WaitGroup
	for i := 0; i < 2*n; i++ {
		alg := localDraftCipher
		if i%2 == 1 {
			alg = mailCipher
		}
		wg.Add(1)
		go func(i, alg int) {
			defer wg.Done()
			der, err := encryptCMS([]byte{byte(i)}, []*x509.Certificate{cert}, alg)
			results[i] = result{alg: alg, der: der, err: err}
		}(i, alg)
	}
	wg.Wait()
	for i, r := range results {
		if r.err != nil {
			t.Fatalf("encrypt %d: %v", i, r.err)
		}
		want := pkcs7.OIDEncryptionAlgorithmAES256GCM
		if r.alg == mailCipher {
			want = pkcs7.OIDEncryptionAlgorithmAES256CBC
		}
		if got := envelopedCipherOID(t, r.der); !got.Equal(want) {
			t.Fatalf("call %d got cipher %v, want %v", i, got, want)
		}
		out, err := decryptCMS(t, r.der, cert, key)
		if err != nil || len(out) != 1 || out[0] != byte(i) {
			t.Fatalf("call %d decrypt = %v, %v", i, out, err)
		}
	}
}
