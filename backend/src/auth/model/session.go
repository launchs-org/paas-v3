package model

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"
)

// SessionTTL は、セッションの有効な長さ(90 日。v2 の refresh token と同じ)。
const SessionTTL = 90 * 24 * time.Hour

// Session は、ログインのセッション 1 つ。値そのものではなく、ハッシュだけを持つ。
type Session struct {
	// TokenHash は、セッションの値の SHA-256(16 進)。
	TokenHash string
	// UserID は、持ち主。
	UserID string
	// IP と UserAgent は、ログインしたときの接続元。
	IP        string
	UserAgent string
	// ExpiresAt は、期限。
	ExpiresAt time.Time
}

// NewSessionToken は、推測できないセッションの値と、DB に入れるそのハッシュを作る。
func NewSessionToken() (string, string, error) {
	raw := make([]byte, 32)
	if _, readError := rand.Read(raw); readError != nil {
		return "", "", fmt.Errorf("乱数を得られません: %w", readError)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	return token, HashSessionToken(token), nil
}

// HashSessionToken は、セッションの値のハッシュを返す。値が十分に長い乱数なので、遅いハッシュにしなくてよい。
func HashSessionToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Expired は、期限が切れているか。
func (session Session) Expired(now time.Time) bool { return !now.Before(session.ExpiresAt) }
