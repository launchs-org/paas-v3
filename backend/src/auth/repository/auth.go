package repository

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/launchs-org/paas-v3/src/auth/model"
)

// 呼び出し側が errors.Is で見分けるエラー。
var (
	// ErrUserNameTaken は、同じユーザー名がすでにあるとき。
	ErrUserNameTaken = errors.New("ユーザー名がすでに使われています")
	// ErrInvitationInvalid は、招待コードが無いか、使用済みか、期限切れのとき。
	ErrInvitationInvalid = errors.New("招待コードが正しくありません")
	// ErrNotFound は、対象が無いとき。
	ErrNotFound = errors.New("見つかりません")
)

// AuthRepository は、認証に関わるテーブルを扱う。
type AuthRepository struct {
	// database は、GORM の接続。
	database *gorm.DB
}

// NewAuthRepository は、リポジトリを作る。
func NewAuthRepository(database *gorm.DB) *AuthRepository {
	return &AuthRepository{database: database}
}

// toModel は、行をモデルにする。
func (row userRow) toModel() model.User {
	return model.User{ID: row.ID, UserName: row.UserName, UserNameLower: row.UserNameLower, PasswordHash: row.PasswordHash,
		Status: row.Status, Role: row.Role, MustChangePassword: row.MustChangePassword}
}

// CreateUser は、利用者を作る。invitationHash が空でなければ、同じトランザクションで招待を使用済みにする(1 回だけ使える)。
func (repo *AuthRepository) CreateUser(ctx context.Context, user model.User, invitationHash string, now time.Time) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if invitationHash != "" {
			result := transaction.Model(&invitationRow{}).
				Where("code_hash = ? AND used_at IS NULL AND revoked_at IS NULL AND expires_at > ?", invitationHash, now).
				Updates(map[string]any{"used_by": user.ID, "used_at": now})
			if result.Error != nil {
				return fmt.Errorf("招待を使用済みにできません: %w", result.Error)
			}
			if result.RowsAffected == 0 {
				return ErrInvitationInvalid
			}
		}
		row := userRow{ID: user.ID, UserName: user.UserName, UserNameLower: user.UserNameLower, PasswordHash: user.PasswordHash,
			Status: user.Status, Role: user.Role, MustChangePassword: user.MustChangePassword, CreatedAt: now, UpdatedAt: now}
		if createError := transaction.Create(&row).Error; createError != nil {
			if errors.Is(createError, gorm.ErrDuplicatedKey) {
				return ErrUserNameTaken
			}
			return fmt.Errorf("利用者を作れません: %w", createError)
		}
		return nil
	})
}

// FindUserByName は、小文字にしたユーザー名で利用者を探す。無ければ ErrNotFound。
func (repo *AuthRepository) FindUserByName(ctx context.Context, lowerName string) (model.User, error) {
	var row userRow
	if findError := repo.database.WithContext(ctx).Where("user_name_lower = ?", lowerName).Take(&row).Error; findError != nil {
		return model.User{}, translateNotFound(findError)
	}
	return row.toModel(), nil
}

// FindUserByID は、ID で利用者を探す。無ければ ErrNotFound。
func (repo *AuthRepository) FindUserByID(ctx context.Context, id string) (model.User, error) {
	var row userRow
	if findError := repo.database.WithContext(ctx).Where("id = ?", id).Take(&row).Error; findError != nil {
		return model.User{}, translateNotFound(findError)
	}
	return row.toModel(), nil
}

// translateNotFound は、GORM の「見つからない」を ErrNotFound にし、他はそのまま包む。
func translateNotFound(findError error) error {
	if errors.Is(findError, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	return fmt.Errorf("DB を読めません: %w", findError)
}

// UpdatePassword は、パスワードのハッシュと、変更の強制の印を更新する。
func (repo *AuthRepository) UpdatePassword(ctx context.Context, userID string, hash string, mustChange bool, now time.Time) error {
	result := repo.database.WithContext(ctx).Model(&userRow{}).Where("id = ?", userID).
		Updates(map[string]any{"password_hash": hash, "must_change_password": mustChange, "updated_at": now})
	if result.Error != nil {
		return fmt.Errorf("パスワードを更新できません: %w", result.Error)
	}
	return nil
}

// SetStatus は、利用者の状態(active か banned)を変える。BAN のときは、同じトランザクションでセッションを全部消す。
func (repo *AuthRepository) SetStatus(ctx context.Context, userID string, status string, now time.Time) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		result := transaction.Model(&userRow{}).Where("id = ?", userID).Updates(map[string]any{"status": status, "updated_at": now})
		if result.Error != nil {
			return fmt.Errorf("状態を更新できません: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrNotFound
		}
		if status == model.StatusBanned {
			if deleteError := transaction.Where("user_id = ?", userID).Delete(&sessionRow{}).Error; deleteError != nil {
				return fmt.Errorf("セッションを消せません: %w", deleteError)
			}
		}
		return nil
	})
}

// SetRole は、役割を変える。
func (repo *AuthRepository) SetRole(ctx context.Context, userID string, role string, now time.Time) error {
	result := repo.database.WithContext(ctx).Model(&userRow{}).Where("id = ?", userID).Updates(map[string]any{"role": role, "updated_at": now})
	if result.Error != nil {
		return fmt.Errorf("役割を更新できません: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// CreateSession は、セッションを保存する。
func (repo *AuthRepository) CreateSession(ctx context.Context, session model.Session, now time.Time) error {
	row := sessionRow{TokenHash: session.TokenHash, UserID: session.UserID, IP: session.IP, UserAgent: session.UserAgent, CreatedAt: now, ExpiresAt: session.ExpiresAt}
	if createError := repo.database.WithContext(ctx).Create(&row).Error; createError != nil {
		return fmt.Errorf("セッションを保存できません: %w", createError)
	}
	return nil
}

// FindSession は、ハッシュでセッションを探す。無ければ ErrNotFound。
func (repo *AuthRepository) FindSession(ctx context.Context, tokenHash string) (model.Session, error) {
	var row sessionRow
	if findError := repo.database.WithContext(ctx).Where("token_hash = ?", tokenHash).Take(&row).Error; findError != nil {
		return model.Session{}, translateNotFound(findError)
	}
	return model.Session{TokenHash: row.TokenHash, UserID: row.UserID, IP: row.IP, UserAgent: row.UserAgent, ExpiresAt: row.ExpiresAt}, nil
}

// DeleteSession は、セッション 1 つを消す(ログアウト)。
func (repo *AuthRepository) DeleteSession(ctx context.Context, tokenHash string) error {
	if deleteError := repo.database.WithContext(ctx).Where("token_hash = ?", tokenHash).Delete(&sessionRow{}).Error; deleteError != nil {
		return fmt.Errorf("セッションを消せません: %w", deleteError)
	}
	return nil
}

// DeleteUserSessions は、利用者のセッションを、keepHash のもの以外すべて消す(パスワードを変えたとき)。
func (repo *AuthRepository) DeleteUserSessions(ctx context.Context, userID string, keepHash string) error {
	deleteError := repo.database.WithContext(ctx).Where("user_id = ? AND token_hash <> ?", userID, keepHash).Delete(&sessionRow{}).Error
	if deleteError != nil {
		return fmt.Errorf("セッションを消せません: %w", deleteError)
	}
	return nil
}

// DeleteUserTokens は、利用者の API トークンをすべて失効させる(管理者がパスワードを再設定したとき)。
func (repo *AuthRepository) DeleteUserTokens(ctx context.Context, userID string, now time.Time) error {
	if revokeError := repo.database.WithContext(ctx).Exec("UPDATE api_tokens SET revoked_at = ? WHERE user_id = ? AND revoked_at IS NULL", now, userID).Error; revokeError != nil {
		return fmt.Errorf("トークンを失効できません: %w", revokeError)
	}
	return nil
}

// DeleteExpiredSessions は、期限が切れたセッションと、古い制限の記録を消す(見回りが呼ぶ)。
func (repo *AuthRepository) DeleteExpiredSessions(ctx context.Context, now time.Time) error {
	if deleteError := repo.database.WithContext(ctx).Where("expires_at <= ?", now).Delete(&sessionRow{}).Error; deleteError != nil {
		return fmt.Errorf("期限切れのセッションを消せません: %w", deleteError)
	}
	if deleteError := repo.database.WithContext(ctx).Where("occurred_at < ?", now.Add(-24*time.Hour)).Delete(&rateLimitEventRow{}).Error; deleteError != nil {
		return fmt.Errorf("古い制限の記録を消せません: %w", deleteError)
	}
	return nil
}

// LockedUntil は、ユーザー名のロックの期限を返す(ロックされていなければゼロ値)。
func (repo *AuthRepository) LockedUntil(ctx context.Context, lowerName string) (time.Time, error) {
	var row loginFailureRow
	findError := repo.database.WithContext(ctx).Where("user_name_lower = ?", lowerName).Take(&row).Error
	if errors.Is(findError, gorm.ErrRecordNotFound) {
		return time.Time{}, nil
	}
	if findError != nil {
		return time.Time{}, fmt.Errorf("ロックの状態を読めません: %w", findError)
	}
	if row.LockedUntil == nil {
		return time.Time{}, nil
	}
	return *row.LockedUntil, nil
}

// RegisterFailure は、ログインの失敗を 1 回数える。maxFailures 回に達したら lockFor の間ロックする。
// 行をロックして数えるので、同時に失敗が来ても数え落とさない。前のロックが切れていれば、数え直す。
func (repo *AuthRepository) RegisterFailure(ctx context.Context, lowerName string, maxFailures int, lockFor time.Duration, now time.Time) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		ensure := transaction.Clauses(clause.OnConflict{DoNothing: true}).Create(&loginFailureRow{UserNameLower: lowerName, UpdatedAt: now})
		if ensure.Error != nil {
			return fmt.Errorf("失敗の記録を作れません: %w", ensure.Error)
		}
		var row loginFailureRow
		if lockError := transaction.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_name_lower = ?", lowerName).Take(&row).Error; lockError != nil {
			return fmt.Errorf("失敗の記録を読めません: %w", lockError)
		}
		count := row.FailedCount + 1
		if row.LockedUntil != nil && !row.LockedUntil.After(now) {
			count = 1
		}
		var lockedUntil *time.Time
		if count >= maxFailures {
			until := now.Add(lockFor)
			lockedUntil = &until
		}
		updateError := transaction.Model(&loginFailureRow{}).Where("user_name_lower = ?", lowerName).
			Updates(map[string]any{"failed_count": count, "locked_until": lockedUntil, "updated_at": now}).Error
		if updateError != nil {
			return fmt.Errorf("失敗を数えられません: %w", updateError)
		}
		return nil
	})
}

// ClearFailures は、ログインに成功したとき、失敗の回数を消す。
func (repo *AuthRepository) ClearFailures(ctx context.Context, lowerName string) error {
	if deleteError := repo.database.WithContext(ctx).Where("user_name_lower = ?", lowerName).Delete(&loginFailureRow{}).Error; deleteError != nil {
		return fmt.Errorf("失敗の回数を消せません: %w", deleteError)
	}
	return nil
}

// RateRule は、IP ごとの回数の制限 1 つ。
type RateRule struct {
	// Kind は、login か signup。IP は、接続元。
	Kind string
	IP   string
	// Limit は、Window の間に許す回数。
	Limit  int
	Window time.Duration
}

// AllowAndRecord は、IP ごとの回数の制限を確かめ、超えていなければ 1 回分を記録する。
// 同じ種類と IP の判断は、アドバイザリロックで順番に行う(同時に来ても上限を超えない)。超えていれば記録を増やさない。
func (repo *AuthRepository) AllowAndRecord(ctx context.Context, rule RateRule, now time.Time) (bool, error) {
	kind, ipAddress, limit, window := rule.Kind, rule.IP, rule.Limit, rule.Window
	allowed := false
	transactionError := repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if lockError := transaction.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", kind+"|"+ipAddress).Error; lockError != nil {
			return fmt.Errorf("ロックを取れません: %w", lockError)
		}
		var used int64
		countError := transaction.Model(&rateLimitEventRow{}).Where("kind = ? AND ip = ? AND occurred_at > ?", kind, ipAddress, now.Add(-window)).Count(&used).Error
		if countError != nil {
			return fmt.Errorf("回数を数えられません: %w", countError)
		}
		if used >= int64(limit) {
			return nil
		}
		allowed = true
		if createError := transaction.Create(&rateLimitEventRow{Kind: kind, IP: ipAddress, OccurredAt: now}).Error; createError != nil {
			return fmt.Errorf("回数を記録できません: %w", createError)
		}
		return nil
	})
	return allowed, transactionError
}

// LoginEvent は、ログイン履歴の 1 件。
type LoginEvent struct {
	// UserID は、利用者(存在しないユーザー名への試行は nil)。
	UserID *string
	// UserNameLower は、試した名前。
	UserNameLower string
	// Kind は、signup か login。
	Kind string
	// Result は、success か failure。
	Result string
	// Reason は、失敗の理由(本人にだけ見せる)。
	Reason string
	// IP と UserAgent は、接続元。
	IP        string
	UserAgent string
	// OccurredAt は、時刻。
	OccurredAt time.Time
}

// RecordEvent は、ログイン履歴を 1 件残す。
func (repo *AuthRepository) RecordEvent(ctx context.Context, event LoginEvent) error {
	row := loginEventRow{UserID: event.UserID, UserNameLower: event.UserNameLower, Kind: event.Kind, Result: event.Result,
		IP: event.IP, UserAgent: event.UserAgent, OccurredAt: event.OccurredAt}
	if event.Reason != "" {
		row.Reason = &event.Reason
	}
	if createError := repo.database.WithContext(ctx).Create(&row).Error; createError != nil {
		return fmt.Errorf("ログイン履歴を残せません: %w", createError)
	}
	return nil
}

// ListEvents は、利用者のログイン履歴を新しい順に返す。
func (repo *AuthRepository) ListEvents(ctx context.Context, userID string, limit int) ([]LoginEvent, error) {
	var rows []loginEventRow
	listError := repo.database.WithContext(ctx).Where("user_id = ?", userID).Order("occurred_at DESC, id DESC").Limit(limit).Find(&rows).Error
	if listError != nil {
		return nil, fmt.Errorf("ログイン履歴を読めません: %w", listError)
	}
	events := make([]LoginEvent, 0, len(rows))
	for _, row := range rows {
		event := LoginEvent{UserID: row.UserID, UserNameLower: row.UserNameLower, Kind: row.Kind, Result: row.Result, IP: row.IP, UserAgent: row.UserAgent, OccurredAt: row.OccurredAt}
		if row.Reason != nil {
			event.Reason = *row.Reason
		}
		events = append(events, event)
	}
	return events, nil
}

// CreateInvitation は、招待を保存する(コードはハッシュだけ)。
func (repo *AuthRepository) CreateInvitation(ctx context.Context, codeHash string, createdBy string, expiresAt time.Time, now time.Time) error {
	row := invitationRow{CodeHash: codeHash, ExpiresAt: expiresAt, CreatedAt: now}
	if createdBy != "" {
		row.CreatedBy = &createdBy
	}
	if createError := repo.database.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; createError != nil {
		return fmt.Errorf("招待を保存できません: %w", createError)
	}
	return nil
}

// CountAdmins は、管理者の数を返す。
func (repo *AuthRepository) CountAdmins(ctx context.Context) (int64, error) {
	var count int64
	if countError := repo.database.WithContext(ctx).Model(&userRow{}).Where("role = ?", model.RoleAdmin).Count(&count).Error; countError != nil {
		return 0, fmt.Errorf("管理者を数えられません: %w", countError)
	}
	return count, nil
}

// IsBlocked は、接続元の IP が、管理者のブロック(期限内のもの)に含まれるかを返す。ログインと登録だけが使う。IP の形が正しくなければ、ブロックされていないとみなす。
func (repo *AuthRepository) IsBlocked(ctx context.Context, ip string, now time.Time) (bool, error) {
	address, parseError := netip.ParseAddr(ip)
	if parseError != nil {
		return false, nil //nolint:nilerr // 読めない IP は、ブロックの範囲に入らない
	}
	var blocked bool
	statement := "SELECT EXISTS (SELECT 1 FROM blocked_ips WHERE network >>= ?::inet AND (expires_at IS NULL OR expires_at > ?))"
	if scanError := repo.database.WithContext(ctx).Raw(statement, address.Unmap().String(), now).Row().Scan(&blocked); scanError != nil {
		return false, fmt.Errorf("ブロックを確かめられません: %w", scanError)
	}
	return blocked, nil
}
