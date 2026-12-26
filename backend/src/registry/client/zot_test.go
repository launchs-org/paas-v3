package client

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/launchs-org/paas-v3/src/registry/model"
)

// TestDelete_404はzotの本文があるときだけ成功 は、URL の間違いなどの 404 を、消せたことにしないことを確かめる。
func TestDelete_404はzotの本文があるときだけ成功(test *testing.T) {
	key, keyError := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if keyError != nil {
		test.Fatal(keyError)
	}
	registry := model.New("push", "pull", "paas-registry", model.Keys{Token: key, Password: []byte("test")}, time.Now)
	for name, testCase := range map[string]struct {
		status  int
		body    string
		success bool
	}{
		"受け付けた":          {http.StatusAccepted, "", true},
		"manifest が無い":   {http.StatusNotFound, `{"errors":[{"code":"MANIFEST_UNKNOWN"}]}`, true},
		"リポジトリが無い":       {http.StatusNotFound, `{"errors":[{"code":"NAME_UNKNOWN"}]}`, true},
		"本文の無い 404":      {http.StatusNotFound, "", false},
		"別の所の 404":       {http.StatusNotFound, "404 page not found\n", false},
		"別の code の 404":  {http.StatusNotFound, `{"errors":[{"code":"UNSUPPORTED"}]}`, false},
		"サーバーの失敗":        {http.StatusInternalServerError, `{"errors":[{"code":"MANIFEST_UNKNOWN"}]}`, false},
		"errors が空の 404": {http.StatusNotFound, `{"errors":[]}`, false},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
			writer.WriteHeader(testCase.status)
			_, _ = writer.Write([]byte(testCase.body))
		}))
		deleteError := NewZot(server.URL, registry).Delete(context.Background(), "p/b", "sha256:0")
		server.Close()
		if (deleteError == nil) != testCase.success {
			test.Errorf("%s: %v でした", name, deleteError)
		}
	}
}
