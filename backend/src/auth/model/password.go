package model

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed" // 利用者がよく使うパスワードの一覧を、バイナリに埋め込むため
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

// パスワードの長さの範囲。
const (
	MinPasswordLength = 12
	MaxPasswordLength = 256
)

// argon2id のパラメータ(OWASP の推奨の範囲。メモリ 64MiB、反復 3、並列 2)。
const (
	argonMemoryKiB = 64 * 1024
	argonTime      = 3
	argonThreads   = 2
	argonKeyBytes  = 32
	argonSaltBytes = 16
)

//go:embed common_passwords.txt
var commonPasswordsText string

// ErrPassword は、パスワードが規則に合わないときのエラー。文は利用者にそのまま見せる。
type ErrPassword struct {
	// Reason は、合わない理由。
	Reason string
}

// Error は、error インターフェースの実装。
func (problem ErrPassword) Error() string { return problem.Reason }

// PasswordPolicy は、パスワードの規則(12 文字以上、よくあるパスワードや単純な並びの拒否、ユーザー名を含めない)。
type PasswordPolicy struct {
	// common は、よくあるパスワードの集合(小文字)。
	common map[string]bool
}

// NewPasswordPolicy は、埋め込んだ一覧を読んで規則を作る。
func NewPasswordPolicy() *PasswordPolicy {
	common := map[string]bool{}
	for _, line := range strings.Split(commonPasswordsText, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			common[trimmed] = true
		}
	}
	return &PasswordPolicy{common: common}
}

// Check は、パスワードが規則に合うかを確かめる。合わなければ ErrPassword。
func (policy *PasswordPolicy) Check(userName string, password string) error {
	if utf8.RuneCountInString(password) < MinPasswordLength {
		return ErrPassword{Reason: "パスワードは 12 文字以上にしてください"}
	}
	if len(password) > MaxPasswordLength {
		return ErrPassword{Reason: "パスワードが長すぎます"}
	}
	lowered := strings.ToLower(password)
	if policy.common[lowered] || policy.common[strings.TrimRight(lowered, "0123456789!@#$%^&*._-")] {
		return ErrPassword{Reason: "よくあるパスワードです。別のものにしてください"}
	}
	if isSimplePattern(lowered) {
		return ErrPassword{Reason: "単純な並びのパスワードです。別のものにしてください"}
	}
	loweredName := strings.ToLower(userName)
	if loweredName == lowered || (len(loweredName) >= 4 && strings.Contains(lowered, loweredName)) {
		return ErrPassword{Reason: "パスワードにユーザー名を含めないでください"}
	}
	return nil
}

// isSimplePattern は、同じ文字や短い並びの繰り返し、連続した文字(abcd…、4321…)かを判断する。
func isSimplePattern(text string) bool {
	runes := []rune(text)
	for period := 1; period <= 4 && period < len(runes); period++ {
		repeating := true
		for index := period; index < len(runes); index++ {
			if runes[index] != runes[index-period] {
				repeating = false
				break
			}
		}
		if repeating {
			return true
		}
	}
	for _, step := range []rune{1, -1} {
		sequential := true
		for index := 1; index < len(runes); index++ {
			if runes[index]-runes[index-1] != step {
				sequential = false
				break
			}
		}
		if sequential {
			return true
		}
	}
	return false
}

// PasswordHasher は、argon2id でパスワードをハッシュにして、照合する。
type PasswordHasher struct{}

// NewPasswordHasher は、ハッシュを作る道具を返す。
func NewPasswordHasher() *PasswordHasher { return &PasswordHasher{} }

// Hash は、パスワードをソルトつきのハッシュ文字列にする。パラメータも文字列に入れるので、あとで強くできる。
func (hasher *PasswordHasher) Hash(password string) (string, error) {
	salt := make([]byte, argonSaltBytes)
	if _, readError := rand.Read(salt); readError != nil {
		return "", fmt.Errorf("乱数を得られません: %w", readError)
	}
	sum := argon2.IDKey([]byte(password), salt, argonTime, argonMemoryKiB, argonThreads, argonKeyBytes)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemoryKiB, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(sum)), nil
}

// ErrHashFormat は、ハッシュの文字列を読めないときのエラー。
var ErrHashFormat = errors.New("パスワードのハッシュを読めません")

// Verify は、パスワードがハッシュと一致するかを、時間の差が出ない比べ方で確かめる。
func (hasher *PasswordHasher) Verify(password string, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, ErrHashFormat
	}
	var memory uint32
	var iterations uint32
	var threads uint8
	if _, scanError := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &threads); scanError != nil {
		return false, ErrHashFormat
	}
	salt, saltError := base64.RawStdEncoding.DecodeString(parts[4])
	want, wantError := base64.RawStdEncoding.DecodeString(parts[5])
	if saltError != nil || wantError != nil || len(want) == 0 {
		return false, ErrHashFormat
	}
	got := argon2.IDKey([]byte(password), salt, iterations, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
