// Package secretbox は、DB に入れる秘密の値を AES-GCM で暗号化して、復号する。
// 鍵は環境変数で渡し、DB やそのバックアップが漏れても値が読めないようにする。
package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

// keyBytes は、AES-256 の鍵の長さ。
const keyBytes = 32

// ErrKey は、鍵の長さが正しくないときのエラー。
var ErrKey = errors.New("暗号化の鍵は 32 バイトでなければなりません")

// ErrCiphertext は、暗号文が壊れているか、鍵が違うときのエラー。
var ErrCiphertext = errors.New("暗号文を復号できません")

// Box は、暗号化と復号を行う。
type Box struct {
	// aead は、AES-GCM。
	aead cipher.AEAD
}

// New は、32 バイトの鍵から Box を作る。
func New(key []byte) (*Box, error) {
	if len(key) != keyBytes {
		return nil, ErrKey
	}
	block, blockError := aes.NewCipher(key)
	if blockError != nil {
		return nil, fmt.Errorf("暗号を準備できません: %w", blockError)
	}
	aead, aeadError := cipher.NewGCM(block)
	if aeadError != nil {
		return nil, fmt.Errorf("暗号を準備できません: %w", aeadError)
	}
	return &Box{aead: aead}, nil
}

// Seal は、平文を暗号化する。毎回違う nonce を先頭に付けるので、同じ平文でも結果は違う。
func (box *Box) Seal(plain []byte) ([]byte, error) {
	nonce := make([]byte, box.aead.NonceSize())
	if _, readError := rand.Read(nonce); readError != nil {
		return nil, fmt.Errorf("乱数を得られません: %w", readError)
	}
	return box.aead.Seal(nonce, nonce, plain, nil), nil
}

// Open は、Seal の結果を復号する。
func (box *Box) Open(sealed []byte) ([]byte, error) {
	size := box.aead.NonceSize()
	if len(sealed) < size {
		return nil, ErrCiphertext
	}
	plain, openError := box.aead.Open(nil, sealed[:size], sealed[size:], nil)
	if openError != nil {
		return nil, ErrCiphertext
	}
	return plain, nil
}
