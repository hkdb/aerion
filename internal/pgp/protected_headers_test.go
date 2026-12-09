package pgp

import (
	"bytes"
	"mime"
	"strings"
	"testing"
)

const testHeaders = "From: Alice <alice@x.test>\r\n" +
	"To: Bob <bob@y.test>\r\n" +
	"Subject: =?utf-8?q?R=C3=A9union_secr=C3=A8te?=\r\n" +
	"Date: Mon, 01 Dec 2026 10:00:00 +0000\r\n" +
	"Message-ID: <m1@aerion>\r\n" +
	"MIME-Version: 1.0\r\n" +
	"Content-Type: text/plain; charset=utf-8\r\n" +
	"Content-Transfer-Encoding: quoted-printable\r\n" +
	"User-Agent: Aerion Email Client"

func headerBlockOf(t *testing.T, raw []byte) (string, string) {
	t.Helper()
	h, b, ok := splitHeaderBlock(raw)
	if !ok {
		t.Fatalf("no header/body split in:\n%s", raw)
	}
	return string(h), string(b)
}

// TestBuildProtectedPart: a signed payload carries every user-facing header,
// no structural header copies, and the v1 tag on its Content-Type.
func TestBuildProtectedPart(t *testing.T) {
	part := buildProtectedPart([]byte(testHeaders), "text/plain; charset=utf-8", "quoted-printable", []byte("hello"), true)
	hdr, body := headerBlockOf(t, part)

	for _, want := range []string{"From: Alice", "To: Bob", "Subject: =?utf-8?q?", "Message-ID: <m1@aerion>", "User-Agent: Aerion"} {
		if !strings.Contains(hdr, want) {
			t.Errorf("protected part missing %q:\n%s", want, hdr)
		}
	}
	if strings.Contains(hdr, "MIME-Version") || strings.Count(hdr, "Content-Type:") != 1 || strings.Count(hdr, "Content-Transfer-Encoding:") != 1 {
		t.Errorf("structural headers copied or duplicated:\n%s", hdr)
	}
	ct := extractHeaderValue([]byte(hdr), "Content-Type")
	_, params, err := mime.ParseMediaType(ct)
	if err != nil || params[ProtectedHeadersParam] != ProtectedHeadersV1 {
		t.Errorf("Content-Type %q lacks protected-headers=v1 (%v)", ct, err)
	}
	if params[HPParam] != HPClear {
		t.Errorf("signed-only payload root lacks RFC 9788 hp=clear: %q", ct)
	}
	if body != "hello" {
		t.Errorf("body = %q", body)
	}
	// Idempotent tags
	if got := withProtectedParam(ct); got != ct {
		t.Errorf("tag added twice: %q", got)
	}
	again := buildProtectedPart([]byte("Subject: s"), ct, "", nil, true)
	if ahdr, _ := headerBlockOf(t, again); strings.Count(ahdr, HPParam+"=") != 1 {
		t.Errorf("hp added twice:\n%s", ahdr)
	}

	// A part that will be wrapped in encryption must not claim hp=clear
	inner := buildProtectedPart([]byte(testHeaders), "text/plain", "", []byte("x"), false)
	ihdr, _ := headerBlockOf(t, inner)
	_, iparams, _ := mime.ParseMediaType(extractHeaderValue([]byte(ihdr), "Content-Type"))
	if _, has := iparams[HPParam]; has || iparams[ProtectedHeadersParam] != ProtectedHeadersV1 {
		t.Errorf("encrypted-inner part params = %v, want v1 without hp", iparams)
	}
}

// TestObscuredPayloadRoundTrip: the encrypted payload is the v1
// multipart/mixed wrapper (Legacy Display first, body second) and
// StripProtectedHeaders recovers the decoded Subject and the original part
// with its transfer encoding intact.
func TestObscuredPayloadRoundTrip(t *testing.T) {
	plain := buildPlainPart("text/plain; charset=utf-8", "quoted-printable", []byte("hello=20world"))
	payload, err := buildObscuredPayload([]byte(testHeaders), plain)
	if err != nil {
		t.Fatal(err)
	}
	hdr, body := headerBlockOf(t, payload)
	mediaType, params, err := mime.ParseMediaType(extractHeaderValue([]byte(hdr), "Content-Type"))
	if err != nil || mediaType != "multipart/mixed" || params[ProtectedHeadersParam] != ProtectedHeadersV1 {
		t.Fatalf("root Content-Type = %q %v (%v)", mediaType, params, err)
	}
	if !strings.Contains(hdr, "From: Alice") || !strings.Contains(hdr, "Subject: =?utf-8?q?") {
		t.Errorf("root lacks copied headers:\n%s", hdr)
	}
	legacyIdx := strings.Index(body, `text/plain; charset=utf-8; protected-headers="v1"`)
	bodyIdx := strings.Index(body, "hello=20world")
	if legacyIdx == -1 || bodyIdx == -1 || legacyIdx > bodyIdx {
		t.Fatalf("legacy display part must come first:\n%s", body)
	}
	if !strings.Contains(body, "Subject: Réunion secrète\r\n") {
		t.Errorf("legacy display part should show the decoded subject:\n%s", body)
	}

	inner, ph := StripProtectedHeaders(payload)
	if !ph.Present || ph.Subject != "Réunion secrète" {
		t.Fatalf("StripProtectedHeaders = %+v", ph)
	}
	ihdr, ibody := headerBlockOf(t, inner)
	if !strings.Contains(ihdr, "Content-Transfer-Encoding: quoted-printable") {
		t.Errorf("transfer encoding lost:\n%s", ihdr)
	}
	if strings.Contains(ihdr, "From:") || strings.Contains(string(inner), "Subject: Réunion") {
		t.Errorf("legacy display part or copied headers leaked into the body part:\n%s", inner)
	}
	if ibody != "hello=20world" {
		t.Errorf("inner body = %q", ibody)
	}
}

// TestStripProtectedHeaders_Variants: untagged payloads pass through, an
// RFC 9788 hp= root yields the Subject without restructuring, a signed
// (non-wrapper) v1 part yields the Subject and is otherwise unchanged, and a
// wrapper with the wrong shape is left alone.
func TestStripProtectedHeaders_Variants(t *testing.T) {
	plain := buildPlainPart("text/plain", "", []byte("x"))
	if out, ph := StripProtectedHeaders(plain); ph.Present || !bytes.Equal(out, plain) {
		t.Errorf("plain payload changed: %+v", ph)
	}

	hp := []byte("Subject: Secret\r\nContent-Type: text/plain; hp=\"cipher\"\r\n\r\nbody")
	if out, ph := StripProtectedHeaders(hp); !ph.Present || ph.Subject != "Secret" || !bytes.Equal(out, hp) {
		t.Errorf("hp= payload: %+v, changed=%v", ph, !bytes.Equal(out, hp))
	}

	signed := buildProtectedPart([]byte(testHeaders), "text/plain", "", []byte("x"), true)
	if out, ph := StripProtectedHeaders(signed); ph.Subject != "Réunion secrète" || !bytes.Equal(out, signed) {
		t.Errorf("signed v1 part: %+v, changed=%v", ph, !bytes.Equal(out, signed))
	}

	// multipart/mixed tagged v1 whose first part is NOT a legacy display part
	wrong := "Subject: S\r\nContent-Type: multipart/mixed; boundary=\"b\"; protected-headers=\"v1\"\r\n\r\n" +
		"--b\r\nContent-Type: text/plain\r\n\r\nreal body\r\n--b\r\nContent-Type: text/plain\r\n\r\nmore\r\n--b--\r\n"
	if out, ph := StripProtectedHeaders([]byte(wrong)); ph.Subject != "S" || string(out) != wrong {
		t.Errorf("non-legacy wrapper must pass through unchanged")
	}

	if out, ph := StripProtectedHeaders([]byte("garbage without headers")); ph.Present || string(out) != "garbage without headers" {
		t.Error("unparseable input must pass through")
	}
}

// TestWriteOuterHeaders: structural headers are dropped, MIME-Version added,
// and the Subject (with continuation) is replaced only when asked.
func TestWriteOuterHeaders(t *testing.T) {
	headers := []byte("From: a@x.test\r\nSubject: long\r\n continued\r\nContent-Type: text/plain\r\nMIME-Version: 1.0")

	var kept bytes.Buffer
	writeOuterHeaders(&kept, headers, false)
	if !strings.Contains(kept.String(), "Subject: long\r\n continued\r\n") || strings.Contains(kept.String(), "Content-Type") {
		t.Errorf("unobscured outer headers wrong:\n%s", kept.String())
	}
	if strings.Count(kept.String(), "MIME-Version") != 1 {
		t.Errorf("MIME-Version must appear once:\n%s", kept.String())
	}

	var hidden bytes.Buffer
	writeOuterHeaders(&hidden, headers, true)
	if !strings.Contains(hidden.String(), "Subject: ...\r\n") || strings.Contains(hidden.String(), "long") || strings.Contains(hidden.String(), "continued") {
		t.Errorf("subject not obscured:\n%s", hidden.String())
	}
	if !strings.Contains(hidden.String(), "From: a@x.test") {
		t.Errorf("other headers dropped:\n%s", hidden.String())
	}
}
