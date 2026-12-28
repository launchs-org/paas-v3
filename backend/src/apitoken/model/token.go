// Package model は、API トークンと CLI の認可の、値と規則を持つ。
package model

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// トークンの権限。
const (
	ScopeRead  = "read"
	ScopeWrite = "write"
)

// tokenPrefix は、トークンの値の頭。誤って書き込んだときに、秘密だと分かるようにする(v2 と同じ)。
const tokenPrefix = "lkt_"

// MaxTokens は、1 人が持てる、使えるトークンの数。
const MaxTokens = 20

// DefaultDays は、期限を選ばなかったときの日数。
const DefaultDays = 90

// maxNameLength は、名前の長さの上限。
const maxNameLength = 60

// Token は、API トークン 1 つ。値そのものではなく、ハッシュだけを持つ。
type Token struct {
	// ID は、失効のときに指す番号。
	ID string
	// UserID は、持ち主。
	UserID string
	// Name は、利用者が付けた名前。
	Name string
	// Hash は、値の SHA-256(16 進)。Prefix は、一覧で見分けるための先頭。
	Hash   string
	Prefix string
	// Scope は、read か write。
	Scope string
	// ProjectIDs は、対象のプロジェクト。空は全部。
	ProjectIDs []string
	// ExpiresAt は、期限。nil は無期限。
	ExpiresAt *time.Time
	// LastUsedAt と CreatedAt は、記録。
	LastUsedAt *time.Time
	CreatedAt  time.Time
}

// Grant は、トークンに持たせる中身(画面の発行と、CLI の認可で同じ)。
type Grant struct {
	// Scope は、read か write。
	Scope string
	// ProjectIDs は、対象のプロジェクト。空は全部。
	ProjectIDs []string
	// Days は、有効な日数。0 は無期限。
	Days int
}

// Validate は、権限と期限が、選べるものかを確かめる。
func (grant Grant) Validate() error {
	if grant.Scope != ScopeRead && grant.Scope != ScopeWrite {
		return errors.New("権限は read か write にしてください")
	}
	if !slices.Contains([]int{0, 30, 90, 365}, grant.Days) {
		return errors.New("期限は 30、90、365 日か、無期限(0)にしてください")
	}
	return nil
}

// ValidateName は、名前の前後の空白を除いて、長さを確かめる。
func ValidateName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" || utf8.RuneCountInString(trimmed) > maxNameLength {
		return "", fmt.Errorf("名前は 1 〜 %d 文字にしてください", maxNameLength)
	}
	return trimmed, nil
}

// NewToken は、推測できない値を作り、DB に入れる形と、1 回だけ見せる値を返す。
func NewToken(id string, userID string, name string, grant Grant, now time.Time) (Token, string, error) {
	secret, secretError := NewSecret()
	if secretError != nil {
		return Token{}, "", secretError
	}
	value := tokenPrefix + secret
	token := Token{ID: id, UserID: userID, Name: name, Hash: Hash(value), Prefix: value[:len(tokenPrefix)+4],
		Scope: grant.Scope, ProjectIDs: append([]string{}, grant.ProjectIDs...), CreatedAt: now}
	if grant.Days > 0 {
		expires := now.Add(time.Duration(grant.Days) * 24 * time.Hour)
		token.ExpiresAt = &expires
	}
	return token, value, nil
}

// NewSecret は、256 ビットの乱数を、URL に入れられる文字にする。
func NewSecret() (string, error) {
	raw := make([]byte, 32)
	if _, readError := rand.Read(raw); readError != nil {
		return "", fmt.Errorf("乱数を得られません: %w", readError)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// Hash は、値のハッシュを返す。値が十分に長い乱数なので、遅いハッシュにしなくてよい。
func Hash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// Expired は、期限が切れているか。
func (token Token) Expired(now time.Time) bool {
	return token.ExpiresAt != nil && !now.Before(*token.ExpiresAt)
}

// Request は、トークンで呼べるかを決めるのに使う、要求の中身。
type Request struct {
	// Reading は、読むだけの要求(GET、HEAD)か。Path は、呼んでいるパス。
	Reading bool
	Path    string
	// ProjectID は、パスが指すプロジェクト(指さなければ空)。
	ProjectID string
}

// 断る理由。
var (
	// ErrSessionOnly は、ログインした画面からだけできる操作。
	ErrSessionOnly = errors.New("この操作は、API トークンではできません。画面からしてください")
	// ErrReadOnly は、読み取りのトークンではできない操作。
	ErrReadOnly = errors.New("このトークンは読み取り専用です")
	// ErrOtherProject は、対象ではないプロジェクト。
	ErrOtherProject = errors.New("このトークンの対象ではないプロジェクトです")
	// ErrAllProjectsOnly は、対象を絞ったトークンではできない操作。
	ErrAllProjectsOnly = errors.New("プロジェクトを絞ったトークンでは、プロジェクトを作れません")
)

// Allow は、この要求をトークンで呼んでよいかを確かめる。
// 呼べる口を数え上げる形にする(後から足した口が、何もしなくても使えてしまわないように)。
func (token Token) Allow(request Request) error {
	if !request.open() {
		return ErrSessionOnly
	}
	restricted := len(token.ProjectIDs) > 0
	if request.inProject() && restricted && !slices.Contains(token.ProjectIDs, request.ProjectID) {
		return ErrOtherProject
	}
	if token.Scope != ScopeWrite && !request.readable() {
		return ErrReadOnly
	}
	if request.Path == projectsPath && !request.Reading && restricted {
		return ErrAllProjectsOnly
	}
	return nil
}

// projectsPath は、プロジェクトの API の先頭。
const projectsPath = "/api/v1/projects"

// inProject は、プロジェクトの中の口か。
func (request Request) inProject() bool { return strings.HasPrefix(request.Path, projectsPath+"/") }

// open は、トークンで呼べる口か。プロジェクトと、その中と、本人の上限とテンプレートの参照。
func (request Request) open() bool {
	if request.inProject() || request.Path == projectsPath {
		return true
	}
	shared := request.Path == "/api/v1/auth/me" || request.Path == "/api/v1/quota" ||
		request.Path == "/api/v1/templates" || strings.HasPrefix(request.Path, "/api/v1/templates/")
	return shared && request.Reading
}

// readable は、読み取りのトークンで呼べるか。秘密の値(env と files)を返す口と、書きかけ(入力した値を返す)は除く。
func (request Request) readable() bool {
	secret := strings.HasSuffix(request.Path, "/values") || (request.inProject() && strings.Contains(request.Path, "/drafts"))
	return request.Reading && !secret
}
