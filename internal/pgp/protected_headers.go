package pgp

import (
	"bytes"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"sort"
	"strings"
)

// Header protection ("Memory Hole" / Autocrypt protected-headers v1, #174).
//
// A PGP/MIME envelope only covers the body, so Subject and the other
// user-facing headers travel in the clear and unsigned. The v1 scheme, which
// Thunderbird, Enigmail and neomutt read and emit, copies every
// non-structural header into the cryptographic payload and marks that
// payload with protected-headers="v1". For encrypted mail the outer Subject
// is replaced by "..." and a Legacy Display part listing the real subject is
// prepended for clients that know nothing about the scheme. RFC 9788 (hp=)
// is accepted when reading but not emitted yet.

const (
	// ProtectedHeadersParam is the Content-Type parameter marking a payload
	// whose MIME headers carry the protected copies.
	ProtectedHeadersParam = "protected-headers"
	// ProtectedHeadersV1 is the only value defined by the Autocrypt draft.
	ProtectedHeadersV1 = "v1"
	// ObscuredSubject replaces the outer Subject of an encrypted message.
	ObscuredSubject = "..."
	// HPParam is the RFC 9788 Content-Type parameter on the payload root;
	// HPClear says the headers are protected by a signature but not encrypted.
	// "cipher" is deliberately not emitted yet: the RFC forbids the separate
	// v1 Legacy Display part that shipping clients rely on.
	HPParam = "hp"
	HPClear = "clear"
)

// ProtectedHeaders is what a reader recovers from a protected payload.
type ProtectedHeaders struct {
	// Present is true when the payload root carried protected-headers="v1"
	// or an RFC 9788 hp= parameter.
	Present bool
	// Subject is the protected (decoded) Subject, "" when none was carried.
	Subject string
}

// isStructuralHeader reports whether a header describes MIME structure and
// therefore must not be copied into (or out of) a protected payload.
func isStructuralHeader(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	return strings.HasPrefix(n, "content-") || n == "mime-version"
}

// protectedHeaderLines returns every non-structural header line (with
// continuations) from headers, CRLF-terminated, ready to sit at the top of a
// cryptographic payload.
func protectedHeaderLines(headers []byte) []byte {
	var buf bytes.Buffer
	skip := false
	for _, line := range strings.Split(string(headers), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		if line[0] == ' ' || line[0] == '\t' {
			if !skip {
				buf.WriteString(line + "\r\n")
			}
			continue
		}
		colon := strings.Index(line, ":")
		skip = colon != -1 && isStructuralHeader(line[:colon])
		if !skip {
			buf.WriteString(line + "\r\n")
		}
	}
	return buf.Bytes()
}

// withProtectedParam appends protected-headers="v1" to a Content-Type value
// unless it already carries the parameter.
func withProtectedParam(contentType string) string {
	if strings.Contains(strings.ToLower(contentType), ProtectedHeadersParam+"=") {
		return contentType
	}
	return contentType + `; ` + ProtectedHeadersParam + `="` + ProtectedHeadersV1 + `"`
}

// buildPlainPart is the pre-#174 payload: the body with just its own
// Content-Type and Content-Transfer-Encoding.
func buildPlainPart(contentType, cte string, body []byte) []byte {
	var buf bytes.Buffer
	buf.WriteString("Content-Type: " + contentType + "\r\n")
	if cte != "" {
		buf.WriteString("Content-Transfer-Encoding: " + cte + "\r\n")
	}
	buf.WriteString("\r\n")
	buf.Write(body)
	return buf.Bytes()
}

// buildProtectedPart is the payload for a signed message, and for an
// encrypted message whose subject is not hidden: the copied headers, then
// the body part tagged protected-headers="v1". hpClear adds the RFC 9788
// hp="clear" tag and is only right when this part is the payload root of a
// message that is signed but not encrypted.
func buildProtectedPart(headers []byte, contentType, cte string, body []byte, hpClear bool) []byte {
	ct := withProtectedParam(contentType)
	if hpClear && !strings.Contains(strings.ToLower(ct), HPParam+"=") {
		ct += `; ` + HPParam + `="` + HPClear + `"`
	}
	var buf bytes.Buffer
	buf.Write(protectedHeaderLines(headers))
	buf.Write(buildPlainPart(ct, cte, body))
	return buf.Bytes()
}

// buildObscuredPayload is the payload for an encrypted message whose outer
// Subject is replaced: copied headers on a multipart/mixed root tagged
// protected-headers="v1", a Legacy Display part showing the real subject to
// clients that do not understand the scheme, then the original body part.
func buildObscuredPayload(headers []byte, plainPart []byte) ([]byte, error) {
	boundary, err := generateBoundary()
	if err != nil {
		return nil, err
	}
	subject := decodeHeaderWords(extractHeaderValue(headers, "Subject"))

	var buf bytes.Buffer
	buf.Write(protectedHeaderLines(headers))
	buf.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=\"%s\"; %s=\"%s\"\r\n\r\n",
		boundary, ProtectedHeadersParam, ProtectedHeadersV1))
	// Legacy Display part
	buf.WriteString("--" + boundary + "\r\n")
	buf.WriteString("Content-Type: text/plain; charset=utf-8; " + ProtectedHeadersParam + "=\"" + ProtectedHeadersV1 + "\"\r\n")
	buf.WriteString("Content-Disposition: inline\r\n")
	buf.WriteString("\r\n")
	buf.WriteString("Subject: " + stripCRLF(subject) + "\r\n")
	buf.WriteString("\r\n")
	// Original body
	buf.WriteString("--" + boundary + "\r\n")
	buf.Write(plainPart)
	buf.WriteString("\r\n")
	buf.WriteString("--" + boundary + "--\r\n")
	return buf.Bytes(), nil
}

// writeOuterHeaders writes the original message's headers for the outer
// (unprotected) envelope: structural headers are dropped (the envelope sets
// its own), MIME-Version is added, and when obscureSubject is set the
// Subject is replaced by "...".
func writeOuterHeaders(buf *bytes.Buffer, headers []byte, obscureSubject bool) {
	skip := false
	for _, line := range strings.Split(string(headers), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		if line[0] == ' ' || line[0] == '\t' {
			if !skip {
				buf.WriteString(line + "\r\n")
			}
			continue
		}
		skip = false
		colon := strings.Index(line, ":")
		if colon != -1 {
			name := strings.ToLower(strings.TrimSpace(line[:colon]))
			switch {
			case isStructuralHeader(name):
				skip = true
				continue
			case obscureSubject && name == "subject":
				buf.WriteString("Subject: " + ObscuredSubject + "\r\n")
				skip = true
				continue
			}
		}
		buf.WriteString(line + "\r\n")
	}
	buf.WriteString("MIME-Version: 1.0\r\n")
}

// StripProtectedHeaders inspects a cryptographic payload (the bytes left
// after decrypting and/or unwrapping a signature). When the payload root
// carries protected headers it returns the protected Subject, and when the
// root is the v1 multipart/mixed wrapper (Legacy Display part + original
// body) it returns the original body part so the display part is never
// rendered. Anything unexpected returns the payload unchanged.
func StripProtectedHeaders(payload []byte) ([]byte, ProtectedHeaders) {
	headers, body, ok := splitHeaderBlock(payload)
	if !ok {
		return payload, ProtectedHeaders{}
	}
	mediaType, params, err := mime.ParseMediaType(extractHeaderValue(headers, "Content-Type"))
	if err != nil {
		return payload, ProtectedHeaders{}
	}
	v1 := params[ProtectedHeadersParam] == ProtectedHeadersV1
	if !v1 && params["hp"] == "" {
		return payload, ProtectedHeaders{}
	}
	ph := ProtectedHeaders{
		Present: true,
		Subject: decodeHeaderWords(extractHeaderValue(headers, "Subject")),
	}
	if !v1 || !strings.EqualFold(mediaType, "multipart/mixed") || params["boundary"] == "" {
		return payload, ph
	}

	mr := multipart.NewReader(bytes.NewReader(body), params["boundary"])
	first, err := mr.NextRawPart()
	if err != nil {
		return payload, ph
	}
	if !isLegacyDisplayPart(first.Header.Get("Content-Type")) {
		return payload, ph
	}
	_, _ = io.Copy(io.Discard, first)
	second, err := mr.NextRawPart()
	if err != nil {
		return payload, ph
	}
	secondBody, err := io.ReadAll(second)
	if err != nil {
		return payload, ph
	}
	if _, err := mr.NextRawPart(); err != io.EOF {
		// The wrapper must hold exactly the display part and the body
		return payload, ph
	}

	// Re-serialize the body part (headers in stable order, CTE untouched)
	var buf bytes.Buffer
	names := make([]string, 0, len(second.Header))
	for name := range second.Header {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		for _, v := range second.Header[name] {
			buf.WriteString(name + ": " + v + "\r\n")
		}
	}
	buf.WriteString("\r\n")
	buf.Write(secondBody)
	return buf.Bytes(), ph
}

// isLegacyDisplayPart reports whether a part is the v1 Legacy Display part.
func isLegacyDisplayPart(contentType string) bool {
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil || params[ProtectedHeadersParam] != ProtectedHeadersV1 {
		return false
	}
	return strings.EqualFold(mediaType, "text/plain") || strings.EqualFold(mediaType, "text/rfc822-headers")
}

// splitHeaderBlock splits a MIME entity into its header block and body.
func splitHeaderBlock(raw []byte) (headers, body []byte, ok bool) {
	if i := bytes.Index(raw, []byte("\r\n\r\n")); i != -1 {
		return raw[:i], raw[i+4:], true
	}
	if i := bytes.Index(raw, []byte("\n\n")); i != -1 {
		return raw[:i], raw[i+2:], true
	}
	return nil, nil, false
}

// decodeHeaderWords decodes RFC 2047 encoded words; undecodable input is
// returned as-is.
func decodeHeaderWords(s string) string {
	decoded, err := new(mime.WordDecoder).DecodeHeader(s)
	if err != nil {
		return s
	}
	return decoded
}

func stripCRLF(s string) string {
	return strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(s)
}
