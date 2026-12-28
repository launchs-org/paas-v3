// Package service は、認証の手順(登録、ログイン、ログアウト、セッションの確認、パスワードの変更)を組み立てる。
package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/launchs-org/paas-v3/src/auth/model"
	"github.com/launchs-org/paas-v3/src/auth/repository"
	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/config"
)

// ロックと回数の制限の値(v2 と同じ)。
const (
	maxFailures       = 5
	lockDuration      = 15 * time.Minute
	loginIPLimit      = 20
	loginIPWindow     = time.Minute
	signupIPLimit     = 10
	signupIPWindow    = time.Hour
	hashMaxConcurrent = 4
	hashWaitLimit     = 2 * time.Second
	historyLimit      = 100
	invitationTTL     = 7 * 24 * time.Hour
)

// AuthStore は、認証が使う保存先(repository が満たす)。
type AuthStore interface {
	CreateUser(ctx context.Context, user model.User, invitationHash string, now time.Time) error
	FindUserByName(ctx context.Context, lowerName string) (model.User, error)
	FindUserByID(ctx context.Context, id string) (model.User, error)
	UpdatePassword(ctx context.Context, userID string, hash string, mustChange bool, now time.Time) error
	SetStatus(ctx context.Context, userID string, status string, now time.Time) error
	SetRole(ctx context.Context, userID string, role string, now time.Time) error
	CreateSession(ctx context.Context, session model.Session, now time.Time) error
	FindSession(ctx context.Context, tokenHash string) (model.Session, error)
	DeleteSession(ctx context.Context, tokenHash string) error
	DeleteUserSessions(ctx context.Context, userID string, keepHash string) error
	DeleteUserTokens(ctx context.Context, userID string, now time.Time) error
	DeleteExpiredSessions(ctx context.Context, now time.Time) error
	LockedUntil(ctx context.Context, lowerName string) (time.Time, error)
	RegisterFailure(ctx context.Context, lowerName string, maxFailures int, lockFor time.Duration, now time.Time) error
	ClearFailures(ctx context.Context, lowerName string) error
	AllowAndRecord(ctx context.Context, rule repository.RateRule, now time.Time) (bool, error)
	RecordEvent(ctx context.Context, event repository.LoginEvent) error
	ListEvents(ctx context.Context, userID string, limit int) ([]repository.LoginEvent, error)
	CreateInvitation(ctx context.Context, codeHash string, createdBy string, expiresAt time.Time, now time.Time) error
	CountAdmins(ctx context.Context) (int64, error)
	IsBlocked(ctx context.Context, ip string, now time.Time) (bool, error)
}

// AuthService は、認証の手順を持つ。
type AuthService struct {
	// store は、保存先。
	store AuthStore
	// policy は、パスワードの規則。
	policy *model.PasswordPolicy
	// hasher は、ハッシュの計算と照合。
	hasher *model.PasswordHasher
	// signupMode は、open か invite。
	signupMode string
	// clock は、今の時刻。
	clock func() time.Time
	// hashSlots は、argon2id の同時計算の数を制限する(1 回で 64MiB を使うため、メモリを守る)。
	hashSlots chan struct{}
	// dummyHash は、存在しないユーザーでも同じ時間をかけるための、照合に使うハッシュ。
	dummyHash string
}

// NewAuthService は、認証のサービスを作る。
func NewAuthService(store AuthStore, signupMode string, clock func() time.Time) (*AuthService, error) {
	hasher := model.NewPasswordHasher()
	dummy, hashError := hasher.Hash(uuid.NewString())
	if hashError != nil {
		return nil, hashError
	}
	return &AuthService{store: store, policy: model.NewPasswordPolicy(), hasher: hasher, signupMode: signupMode, clock: clock,
		hashSlots: make(chan struct{}, hashMaxConcurrent), dummyHash: dummy}, nil
}

// Client は、要求した人の接続元。
type Client struct {
	// IP は、接続元の IP。
	IP string
	// UserAgent は、ブラウザの名前。
	UserAgent string
}

// Credentials は、ログインや登録で受け取る値。
type Credentials struct {
	// UserName と Password は、入力。
	UserName string
	Password string
	// InvitationCode は、招待制のときの招待コード。
	InvitationCode string
}

// LoggedIn は、ログインや登録に成功した結果。
type LoggedIn struct {
	// User は、利用者。
	User model.User
	// Token は、Cookie に入れるセッションの値。DB にはハッシュだけを入れる。
	Token string
	// ExpiresAt は、セッションの期限。
	ExpiresAt time.Time
}

// hash は、同時計算の数を制限して、パスワードをハッシュにする。
func (svc *AuthService) hash(ctx context.Context, password string) (string, error) {
	if acquireError := svc.acquire(ctx); acquireError != nil {
		return "", acquireError
	}
	defer func() { <-svc.hashSlots }()
	hashed, hashError := svc.hasher.Hash(password)
	if hashError != nil {
		return "", apperror.Internal(hashError)
	}
	return hashed, nil
}

// verify は、同時計算の数を制限して、パスワードを照合する。
func (svc *AuthService) verify(ctx context.Context, password string, encoded string) (bool, error) {
	if acquireError := svc.acquire(ctx); acquireError != nil {
		return false, acquireError
	}
	defer func() { <-svc.hashSlots }()
	matched, verifyError := svc.hasher.Verify(password, encoded)
	if verifyError != nil {
		return false, apperror.Internal(verifyError)
	}
	return matched, nil
}

// acquire は、計算の枠を取る。2 秒待っても取れなければ、失敗に数えない 429 を返す。
func (svc *AuthService) acquire(ctx context.Context) error {
	timer := time.NewTimer(hashWaitLimit)
	defer timer.Stop()
	select {
	case svc.hashSlots <- struct{}{}:
		return nil
	case <-timer.C:
		return apperror.TooManyRequests("混み合っています。少し待ってからやり直してください")
	case <-ctx.Done():
		return apperror.Internal(ctx.Err())
	}
}

// startSession は、セッションを作って保存し、Cookie に入れる値を返す。
func (svc *AuthService) startSession(ctx context.Context, user model.User, client Client) (LoggedIn, error) {
	token, tokenHash, tokenError := model.NewSessionToken()
	if tokenError != nil {
		return LoggedIn{}, apperror.Internal(tokenError)
	}
	now := svc.clock()
	session := model.Session{TokenHash: tokenHash, UserID: user.ID, IP: client.IP, UserAgent: client.UserAgent, ExpiresAt: now.Add(model.SessionTTL)}
	if createError := svc.store.CreateSession(ctx, session, now); createError != nil {
		return LoggedIn{}, apperror.Internal(createError)
	}
	return LoggedIn{User: user, Token: token, ExpiresAt: session.ExpiresAt}, nil
}

// newInvitationCode は、推測できない招待コードを作る。
func newInvitationCode() (string, error) {
	raw := make([]byte, 32)
	if _, readError := rand.Read(raw); readError != nil {
		return "", errors.New("乱数を得られません")
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// SignupMode は、登録の受け付け方(画面が招待コードの欄を出すかどうかに使う)。
func (svc *AuthService) SignupMode() string { return svc.signupMode }

// inviteOnly は、招待制か。
func (svc *AuthService) inviteOnly() bool { return svc.signupMode == config.SignupInvite }
