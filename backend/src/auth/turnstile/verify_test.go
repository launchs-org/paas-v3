package turnstile

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVerify(test *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.FormValue("secret") != "the-secret" {
			writer.WriteHeader(http.StatusForbidden)
			return
		}
		if request.FormValue("response") == "good" {
			_, _ = writer.Write([]byte(`{"success":true}`))
			return
		}
		_, _ = writer.Write([]byte(`{"success":false}`))
	}))
	defer server.Close()
	verifier := NewVerifier("the-secret", server.URL)
	for token, want := range map[string]bool{"good": true, "bad": false, "": false, strings.Repeat("a", 2049): false} {
		passed, verifyError := verifier.Verify(context.Background(), token, "192.0.2.1")
		if verifyError != nil || passed != want {
			test.Errorf("token の長さ %d: passed=%v error=%v", len(token), passed, verifyError)
		}
	}
	// 問い合わせができないときは、通さずに error にする。
	if passed, verifyError := NewVerifier("wrong", server.URL).Verify(context.Background(), "good", ""); passed || verifyError == nil {
		test.Errorf("状態 403 のとき: passed=%v error=%v", passed, verifyError)
	}
}
