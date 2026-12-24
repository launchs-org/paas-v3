// Package model は、プロジェクト(runtime の Tenant 1 つ)の値と規則を持つ。
package model

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// プロジェクトの状態。
const (
	StatusCreating = "creating"
	StatusActive   = "active"
	StatusDeleting = "deleting"
)

// ErrName は、プロジェクトの名前が正しくないときのエラー。
var ErrName = errors.New("プロジェクトの名前は 1〜50 文字で、制御文字は使えません")

// Project は、プロジェクト 1 つ。
type Project struct {
	// ID は、プロジェクトの ID。
	ID string
	// UserID は、持ち主。
	UserID string
	// Name は、画面に出す名前。
	Name string
	// TenantID は、runtime の Tenant の ID(作る前は空)。
	TenantID string
	// Status は、creating、active、deleting。
	Status string
	// CreatedAt は、作った時刻(RFC 3339)。
	CreatedAt string
}

// ValidateName は、名前の前後の空白を除いて、1〜50 文字で制御文字を含まないかを確かめる。
func ValidateName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	length := utf8.RuneCountInString(trimmed)
	if length < 1 || length > 50 {
		return "", ErrName
	}
	for _, character := range trimmed {
		if unicode.IsControl(character) {
			return "", ErrName
		}
	}
	return trimmed, nil
}

// Usable は、中のものを作ったり変えたりできる状態か(Tenant ができていて、消している途中でない)。
func (project Project) Usable() bool { return project.Status == StatusActive && project.TenantID != "" }
