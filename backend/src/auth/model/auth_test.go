package model_test

import (
	"errors"
	"testing"
	"time"

	"github.com/launchs-org/paas-v3/src/auth/model"
)

// TestPasswordPolicy は、パスワードの規則を確かめる。
func TestPasswordPolicy(test *testing.T) {
	policy := model.NewPasswordPolicy()
	cases := []struct {
		name     string
		userName string
		password string
		ok       bool
	}{
		{"十分に長い", "alice", "correct-horse-battery-9X", true},
		{"短い", "alice", "short-1A", false},
		{"よくあるパスワード", "alice", "password1234", false},
		{"ユーザー名を含む", "alice", "alice-is-the-best-1", false},
		{"同じ文字の繰り返し", "alice", "aaaaaaaaaaaaaaaa", false},
		{"連番", "alice", "123456789012", false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			checkError := policy.Check(testCase.userName, testCase.password)
			if (checkError == nil) != testCase.ok {
				test.Fatalf("結果が違います: %v", checkError)
			}
			var problem model.ErrPassword
			if checkError != nil && !errors.As(checkError, &problem) {
				test.Errorf("ErrPassword ではありません: %v", checkError)
			}
		})
	}
}

// TestPasswordHasher は、ハッシュの検証(正しいものは通り、違うものは通らず、毎回塩が違う)を確かめる。
func TestPasswordHasher(test *testing.T) {
	hasher := model.NewPasswordHasher()
	first, firstError := hasher.Hash("correct-horse-battery-9X")
	second, secondError := hasher.Hash("correct-horse-battery-9X")
	if firstError != nil || secondError != nil || first == second {
		test.Fatalf("ハッシュが正しくありません: %v %v", firstError, secondError)
	}
	if matched, verifyError := hasher.Verify("correct-horse-battery-9X", first); verifyError != nil || !matched {
		test.Errorf("正しいパスワードが通りません: %v", verifyError)
	}
	if matched, _ := hasher.Verify("wrong-password-12345", first); matched {
		test.Error("違うパスワードが通りました")
	}
}

// TestValidateUserName は、ユーザー名の形を確かめる。
func TestValidateUserName(test *testing.T) {
	cases := []struct {
		name string
		in   string
		ok   bool
	}{
		{"英数字", "alice_01", true},
		{"前後の空白は除く", "  alice  ", true},
		{"短い", "ab", false},
		{"日本語", "あいうえお", false},
		{"記号", "a!ice", false},
		{"長い", "a1234567890123456789012345678901234", false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			_, nameError := model.ValidateUserName(testCase.in)
			if (nameError == nil) != testCase.ok {
				test.Fatalf("結果が違います: %v", nameError)
			}
		})
	}
}

// TestSessionToken は、トークンが毎回違い、保存するのはハッシュだけで、期限が判断できることを確かめる。
func TestSessionToken(test *testing.T) {
	token, hash, tokenError := model.NewSessionToken()
	other, _, otherError := model.NewSessionToken()
	if tokenError != nil || otherError != nil || token == other {
		test.Fatal("トークンが正しくありません")
	}
	if model.HashSessionToken(token) != hash || hash == token {
		test.Error("ハッシュが一致しません")
	}
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	session := model.Session{ExpiresAt: now.Add(time.Hour)}
	if session.Expired(now) || !session.Expired(now.Add(time.Hour)) {
		test.Error("期限の判断が違います")
	}
}
