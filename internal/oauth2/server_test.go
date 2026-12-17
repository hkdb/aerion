package oauth2

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// callbackResult drains the single-slot result channel without blocking.
func callbackResult(s *CallbackServer) (CallbackResult, bool) {
	select {
	case r := <-s.resultCh:
		return r, true
	default:
		return CallbackResult{}, false
	}
}

func hitCallback(s *CallbackServer, rawQuery string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/callback?"+rawQuery, nil)
	s.handleCallback(rec, req)
	return rec
}

// TestHandleCallback_IgnoresForeignState (security report item 18): a request
// without this flow's state is answered but never becomes the flow's result.
func TestHandleCallback_IgnoresForeignState(t *testing.T) {
	s := NewCallbackServer("expected")

	rec := hitCallback(s, "state=other&code=stolen")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if _, ok := callbackResult(s); ok {
		t.Fatal("foreign-state request must not be delivered as the result")
	}

	// The real redirect still completes the flow afterwards
	rec = hitCallback(s, "state=expected&code=real")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	r, ok := callbackResult(s)
	if !ok || r.Code != "real" || r.State != "expected" {
		t.Fatalf("result = %+v, ok=%v", r, ok)
	}
}

// TestHandleCallback_ProviderErrorStillDelivered: a matching-state error
// response (user cancelled at the provider) ends the flow as before.
func TestHandleCallback_ProviderErrorStillDelivered(t *testing.T) {
	s := NewCallbackServer("st")
	rec := hitCallback(s, "state=st&error=access_denied&error_description=User+cancelled")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	r, ok := callbackResult(s)
	if !ok || r.Error != "access_denied" || r.ErrorDescription != "User cancelled" {
		t.Fatalf("result = %+v, ok=%v", r, ok)
	}
	if !strings.Contains(rec.Body.String(), "access_denied") {
		t.Fatal("error page should show the provider's error code")
	}
}

// TestHandleCallback_EscapesErrorText: error and error_description are
// rendered as text, not markup.
func TestHandleCallback_EscapesErrorText(t *testing.T) {
	s := NewCallbackServer("st")
	rec := hitCallback(s, "state=st&error=%3Cscript%3Ealert(1)%3C/script%3E&error_description=%3Cimg+src%3Dx+onerror%3Dalert(2)%3E")
	body := rec.Body.String()
	if strings.Contains(body, "<script>") || strings.Contains(body, "<img") {
		t.Fatalf("error page reflects markup unescaped:\n%s", body)
	}
	if !strings.Contains(body, "&lt;script&gt;") || !strings.Contains(body, "&lt;img") {
		t.Fatalf("escaped error text missing from page:\n%s", body)
	}
}
