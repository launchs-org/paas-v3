package model

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// TestAttachAndAccess は、認証情報と pull の権限が、自分のプロジェクトの下だけに付くことを確かめる。
func TestAttachAndAccess(test *testing.T) {
	key, keyError := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if keyError != nil {
		test.Fatal(keyError)
	}
	registry := New("push:5000", "localhost:30501", "paas-registry", Keys{Token: key, Password: []byte("secret")}, time.Now)
	for image, want := range map[string]bool{
		"localhost:30501/mine/app@sha256:aa": true, "localhost:30501/other/app@sha256:aa": false,
		"localhost:30501/mine-more/app": false, "nginx:1": false, "evil.example/mine/app": false,
	} {
		spec := runtime.SpecInput{Image: image}
		registry.Attach("mine", &spec)
		if (spec.ImagePullAuth != nil) != want {
			test.Fatalf("%s: 認証情報の有無が違います", image)
		}
	}
	if projectID, ok := registry.Authenticate("p-mine", registry.Password("mine")); !ok || projectID != "mine" {
		test.Fatal("正しいパスワードが通りません")
	}
	for _, pair := range [][2]string{{"p-other", registry.Password("mine")}, {"mine", registry.Password("mine")}, {"p-mine", ""}} {
		if _, ok := registry.Authenticate(pair[0], pair[1]); ok {
			test.Fatalf("%s が通りました", pair[0])
		}
	}
	access := PullAccess("mine", []string{"repository:mine/app:pull,push", "repository:other/app:pull", "repository:mine/x:push", "registry:catalog:*"})
	if len(access) != 1 || access[0].Name != "mine/app" || strings.Join(access[0].Actions, ",") != ActionPull {
		test.Fatalf("権限が違います: %+v", access)
	}
	token, tokenError := registry.Token("p-mine", access, time.Minute)
	if tokenError != nil {
		test.Fatal(tokenError)
	}
	parts := strings.Split(token, ".")
	signature, _ := base64.RawURLEncoding.DecodeString(parts[2])
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(&key.PublicKey, digest[:], new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])) {
		test.Fatal("署名を確かめられません")
	}
}

// TestPullAccess_削除を許さない は、利用者に渡す token の範囲に、削除と push が入らないことを確かめる。
func TestPullAccess_削除を許さない(test *testing.T) {
	for _, scope := range []string{"repository:p/b:delete", "repository:p/b:*", "repository:p/b:push,delete", "registry:catalog:*"} {
		if access := PullAccess("p", []string{scope}); len(access) != 0 {
			test.Errorf("%s には何も許さないはずが %+v でした", scope, access)
		}
	}
	access := PullAccess("p", []string{"repository:p/b:pull,push,delete"})
	if len(access) != 1 || len(access[0].Actions) != 1 || access[0].Actions[0] != ActionPull {
		test.Errorf("pull だけのはずが %+v でした", access)
	}
}
