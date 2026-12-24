// Package model は、認証の値と規則(ユーザー名、パスワード、セッション)を持つ。DB にも HTTP にも触れない。
package model

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// 利用者の役割と状態。
const (
	RoleUser     = "user"
	RoleAdmin    = "admin"
	StatusActive = "active"
	StatusBanned = "banned"
)

// ErrUserName は、ユーザー名の形が正しくないときのエラー。
var ErrUserName = errors.New("ユーザー名は 3〜32 文字の英数字、-、_ だけにしてください")

// User は、利用者 1 人。
type User struct {
	// ID は、利用者の ID。
	ID string
	// UserName は、画面に出すユーザー名(入力のまま)。
	UserName string
	// UserNameLower は、重複の判定に使う、小文字にしたユーザー名。
	UserNameLower string
	// PasswordHash は、パスワードのハッシュ(argon2id)。API には出さない。
	PasswordHash string
	// Status は、active か banned。
	Status string
	// Role は、user か admin。
	Role string
	// MustChangePassword は、一時発行のパスワードで、変更するまで他の操作をさせないとき true。
	MustChangePassword bool
}

// ValidateUserName は、ユーザー名が 3〜32 文字の英数字、-、_ だけかを確かめ、前後の空白を除いた名前を返す。
func ValidateUserName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	length := utf8.RuneCountInString(trimmed)
	if length < 3 || length > 32 {
		return "", ErrUserName
	}
	for _, character := range trimmed {
		isLetter := (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z')
		isDigit := character >= '0' && character <= '9'
		if !isLetter && !isDigit && character != '-' && character != '_' {
			return "", ErrUserName
		}
	}
	return trimmed, nil
}

// NewUser は、検証済みのユーザー名とハッシュから、一般の利用者を作る。
func NewUser(id string, userName string, passwordHash string) (User, error) {
	validated, nameError := ValidateUserName(userName)
	if nameError != nil {
		return User{}, nameError
	}
	return User{ID: id, UserName: validated, UserNameLower: strings.ToLower(validated), PasswordHash: passwordHash, Status: StatusActive, Role: RoleUser}, nil
}

// Active は、ログインして使える状態か(BAN されていないか)。
func (user User) Active() bool { return user.Status == StatusActive }

// IsAdmin は、管理者か。
func (user User) IsAdmin() bool { return user.Role == RoleAdmin }
