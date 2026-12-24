// Package model は、管理者の機能の値と規則(監査ログの操作名、上限の上書きの範囲、IP のブロックの範囲、一覧の続きの印)を持つ。DB にも HTTP にも触れない。
package model

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"
	"unicode/utf8"
)

// 監査ログの操作の名前。
const (
	ActionUserBan          = "user_ban"
	ActionUserUnban        = "user_unban"
	ActionUserUnlock       = "user_unlock"
	ActionPasswordReset    = "password_reset"
	ActionRoleChange       = "role_change"
	ActionInvitationNew    = "invitation_create"
	ActionInvitationRevoke = "invitation_revoke"
	ActionIPBlock          = "ip_block"
	ActionIPUnblock        = "ip_unblock"
	ActionQuotaDefaults    = "quota_defaults_update"
	ActionQuotaUser        = "quota_user_update"
)

// 上限と入力の範囲。
const (
	// MaxQuotaValue は、上限に入れられる最大の値(v2 と同じ)。
	MaxQuotaValue = 1_000_000
	// MaxInvitationHours は、招待の期限の上限(30 日)。DefaultInvitationHours は、省いたときの期限(7 日)。
	MaxInvitationHours     = 720
	DefaultInvitationHours = 168
	// MaxNoteBytes と MaxReasonBytes は、招待のメモと、ブロックの理由の大きさの上限。
	MaxNoteBytes   = 200
	MaxReasonBytes = 200
	// MaxBlockHours は、ブロックの期限の上限(1 年)。
	MaxBlockHours = 8760
)

// 入力の誤り。文は利用者にそのまま見せる。
var (
	// ErrRole は、役割が正しくないとき。
	ErrRole = errors.New("role は user か admin にしてください")
	// ErrNote は、招待のメモが長すぎるとき。
	ErrNote = errors.New("メモは 200 バイトまでです")
	// ErrReason は、理由が長すぎるとき。
	ErrReason = errors.New("理由は 200 バイトまでです")
	// ErrHours は、期限の時間が範囲外のとき。
	ErrHours = errors.New("期限の時間が範囲外です")
	// ErrNetwork は、IP か範囲の形が正しくないとき。
	ErrNetwork = errors.New("network は IP アドレスか CIDR(203.0.113.0/24 など)にしてください")
	// ErrQuota は、上限の値が範囲外のとき。
	ErrQuota = errors.New("上限は 0 〜 1000000 の整数にしてください")
	// ErrQuotaRequired は、既定の上限に足りない項目があるとき。
	ErrQuotaRequired = errors.New("全体の上限は、すべての項目を入れてください")
)

// ValidateRole は、役割が user か admin かを確かめる。
func ValidateRole(role string) error {
	if role != "user" && role != "admin" {
		return ErrRole
	}
	return nil
}

// ValidateText は、文字列が maxBytes バイト以内で、正しい UTF-8 かを確かめる。
func ValidateText(text string, maxBytes int, tooLong error) (string, error) {
	trimmed := strings.TrimSpace(text)
	if len(trimmed) > maxBytes || !utf8.ValidString(trimmed) {
		return "", tooLong
	}
	return trimmed, nil
}

// ParseNetwork は、IP アドレスか CIDR を読む。ホスト部は落とす(203.0.113.7/24 は 203.0.113.0/24)。IPv4 を IPv6 の形で書いたものは、IPv4 にそろえる。
func ParseNetwork(text string) (netip.Prefix, error) {
	trimmed := strings.TrimSpace(text)
	if prefix, prefixError := netip.ParsePrefix(trimmed); prefixError == nil {
		return normalize(prefix), nil
	}
	address, addressError := netip.ParseAddr(trimmed)
	if addressError != nil {
		return netip.Prefix{}, ErrNetwork
	}
	address = address.Unmap()
	return netip.PrefixFrom(address, address.BitLen()), nil
}

// normalize は、IPv4 にそろえて、ホスト部を落とす。
func normalize(prefix netip.Prefix) netip.Prefix {
	address := prefix.Addr()
	bits := prefix.Bits()
	if address.Is4In6() {
		address = address.Unmap()
		bits -= 96
	}
	if bits < 0 {
		bits = 0
	}
	return netip.PrefixFrom(address, bits).Masked()
}

// Contains は、範囲が IP を含むか(含むなら、その範囲のブロックは、操作している本人を締め出す)。IP が読めなければ false。
func Contains(prefix netip.Prefix, ip string) bool {
	address, parseError := netip.ParseAddr(strings.TrimSpace(ip))
	if parseError != nil {
		return false
	}
	return prefix.Contains(address.Unmap())
}

// QuotaOverrides は、利用者ごとの上限の上書き。nil の項目は、全体の既定を使う。
type QuotaOverrides struct {
	// Projects 以下は、上限の項目(quota の Limits と同じ)。
	Projects      *int `json:"projects"`
	Workloads     *int `json:"workloads"`
	Volumes       *int `json:"volumes"`
	VolumeTotalMB *int `json:"volume_total_mb"`
	VolumeMB      *int `json:"volume_mb"`
	CPUMillis     *int `json:"cpu_millis"`
	MemoryMB      *int `json:"memory_mb"`
}

// Fields は、項目の名前と値の並び(検証と監査ログの文に使う)。
func (overrides QuotaOverrides) Fields() []QuotaField {
	return []QuotaField{
		{"projects", overrides.Projects}, {"workloads", overrides.Workloads}, {"volumes", overrides.Volumes}, {"volume_total_mb", overrides.VolumeTotalMB},
		{"volume_mb", overrides.VolumeMB}, {"cpu_millis", overrides.CPUMillis}, {"memory_mb", overrides.MemoryMB},
	}
}

// QuotaField は、上限の項目 1 つ。
type QuotaField struct {
	// Name は、項目の名前。Value は、値(上書きが無ければ nil)。
	Name  string
	Value *int
}

// Validate は、値が範囲(0 〜 1000000)の中にあるかを確かめる。
func (overrides QuotaOverrides) Validate() error {
	for _, field := range overrides.Fields() {
		if field.Value != nil && (*field.Value < 0 || *field.Value > MaxQuotaValue) {
			return fmt.Errorf("%w(%s)", ErrQuota, field.Name)
		}
	}
	return nil
}

// ValidateDefaults は、全体の既定として、すべての項目があり、範囲の中にあるかを確かめる。
func (overrides QuotaOverrides) ValidateDefaults() error {
	for _, field := range overrides.Fields() {
		if field.Value == nil {
			return fmt.Errorf("%w(%s)", ErrQuotaRequired, field.Name)
		}
	}
	return overrides.Validate()
}

// Describe は、監査ログに残す、上限の文(例: projects=20 workloads=既定)。値は秘密ではない。
func (overrides QuotaOverrides) Describe() string {
	parts := make([]string, 0, 7)
	for _, field := range overrides.Fields() {
		if field.Value == nil {
			parts = append(parts, field.Name+"=既定")
			continue
		}
		parts = append(parts, fmt.Sprintf("%s=%d", field.Name, *field.Value))
	}
	return strings.Join(parts, " ")
}

// Cursor は、一覧の続きの印(時刻と ID、または番号)を、URL に入れられる文字列にする。
func Cursor(parts ...string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strings.Join(parts, "|")))
}

// ParseCursor は、続きの印を、count 個の部分に戻す。空の印は、先頭からを表す(nil)。形が違えば false。
func ParseCursor(cursor string, count int) ([]string, bool) {
	if cursor == "" {
		return nil, true
	}
	decoded, decodeError := base64.RawURLEncoding.DecodeString(cursor)
	if decodeError != nil {
		return nil, false
	}
	parts := strings.Split(string(decoded), "|")
	return parts, len(parts) == count
}

// ParseTimeCursor は、時刻と ID の続きの印を読む。
func ParseTimeCursor(cursor string) (time.Time, string, bool, bool) {
	parts, ok := ParseCursor(cursor, 2)
	if !ok {
		return time.Time{}, "", false, false
	}
	if parts == nil {
		return time.Time{}, "", false, true
	}
	moment, parseError := time.Parse(time.RFC3339Nano, parts[0])
	if parseError != nil {
		return time.Time{}, "", false, false
	}
	return moment, parts[1], true, true
}

// AuditEntry は、監査ログに残す 1 件(誰が、何を、何に対して)。detail に秘密の値を入れない(パスワード、招待コード、鍵)。
type AuditEntry struct {
	// ActorID と ActorName は、操作した管理者。
	ActorID   string
	ActorName string
	// Action は、操作の名前(上の定数)。Target は、対象(利用者の ID、招待の ID、IP など)。Detail は、補足。
	Action string
	Target string
	Detail string
	// IP は、操作した接続元。
	IP string
}
