package model

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// AuthorizationTTL は、CLI の認可を待つ長さ。
const AuthorizationTTL = 10 * time.Minute

// PollInterval は、CLI が許可を確かめる間隔。
const PollInterval = 3 * time.Second

// 認可の状態。
const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusDenied   = "denied"
)

// userCodeLetters は、確認コードの文字。読み違えやすいもの(0 と O、1 と I)と、母音(言葉にならないように)を除く。
const userCodeLetters = "BCDFGHJKLMNPQRSTVWXZ23456789"

// Authorization は、CLI の認可 1 つ。
type Authorization struct {
	// DeviceHash は、CLI だけが持つ値のハッシュ。
	DeviceHash string
	// UserCode は、人が見比べる確認コード(XXXX-XXXX)。
	UserCode string
	// ClientName と IP は、認可を始めた端末。
	ClientName string
	IP         string
	// Status は、pending、approved、denied。
	Status string
	// UserID は、許可した利用者。Grant は、許可した中身。
	UserID string
	Grant  Grant
	// ExpiresAt は、待つ期限。
	ExpiresAt time.Time
}

// Expired は、待つ期限が切れているか。
func (authorization Authorization) Expired(now time.Time) bool {
	return !now.Before(authorization.ExpiresAt)
}

// NewUserCode は、確認コードを作る。
func NewUserCode() (string, error) {
	var code strings.Builder
	for index := range 8 {
		if index == 4 {
			code.WriteByte('-')
		}
		picked, pickError := rand.Int(rand.Reader, big.NewInt(int64(len(userCodeLetters))))
		if pickError != nil {
			return "", fmt.Errorf("乱数を得られません: %w", pickError)
		}
		code.WriteByte(userCodeLetters[picked.Int64()])
	}
	return code.String(), nil
}
