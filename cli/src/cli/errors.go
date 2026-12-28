// Package cli は、コマンドの型、引数の読み取り、終了コード、出力を持つ(launchs の中身は知らない)。
package cli

import (
	"errors"
	"fmt"
)

// 終了コード(v2 の CLI と同じ)。
const (
	ExitOK          = 0
	ExitFailed      = 1
	ExitUsage       = 2
	ExitAuth        = 3
	ExitNotFound    = 4
	ExitConflict    = 5
	ExitUnavailable = 6
	ExitWait        = 7
	ExitInvalid     = 8
)

// Error は、終了コードと、機械が読める種類を持つエラー。
type Error struct {
	// Kind は、サーバーのエラーの code か、CLI の種類。
	Kind string
	// Message は、人に見せる文。
	Message string
	// Code は、終了コード。
	Code int
}

// Error は、人に見せる文を返す。
func (failure *Error) Error() string { return failure.Message }

// Usage は、使い方の間違い(サーバーには何も送っていない)。
func Usage(format string, args ...any) *Error {
	return &Error{Kind: "usage", Message: fmt.Sprintf(format, args...), Code: ExitUsage}
}

// Fail は、種類と終了コードを指定したエラー。
func Fail(code int, kind string, format string, args ...any) *Error {
	return &Error{Kind: kind, Message: fmt.Sprintf(format, args...), Code: code}
}

// asError は、どんなエラーも Error の形にする。
func asError(err error) *Error {
	var failure *Error
	if errors.As(err, &failure) {
		return failure
	}
	return &Error{Kind: "error", Message: err.Error(), Code: ExitFailed}
}
