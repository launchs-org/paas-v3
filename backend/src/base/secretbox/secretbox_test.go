package secretbox_test

import (
	"bytes"
	"testing"

	"github.com/launchs-org/paas-v3/src/base/secretbox"
)

// TestBox は、暗号化して戻せること、毎回違う暗号文になること、改ざんと違う鍵を断ることを確かめる。
func TestBox(test *testing.T) {
	box, newError := secretbox.New(bytes.Repeat([]byte{7}, 32))
	if newError != nil {
		test.Fatal(newError)
	}
	first, _ := box.Seal([]byte("secret"))
	second, _ := box.Seal([]byte("secret"))
	if bytes.Equal(first, second) || bytes.Contains(first, []byte("secret")) {
		test.Fatal("暗号文が平文を含むか、毎回同じです")
	}
	plain, openError := box.Open(first)
	if openError != nil || string(plain) != "secret" {
		test.Fatalf("戻せません: %v", openError)
	}
	first[len(first)-1] ^= 1
	if _, tamperedError := box.Open(first); tamperedError == nil {
		test.Error("改ざんを断っていません")
	}
	other, _ := secretbox.New(bytes.Repeat([]byte{8}, 32))
	if _, wrongKeyError := other.Open(second); wrongKeyError == nil {
		test.Error("違う鍵で開けました")
	}
	if _, shortError := secretbox.New([]byte("short")); shortError == nil {
		test.Error("短い鍵を断っていません")
	}
}
