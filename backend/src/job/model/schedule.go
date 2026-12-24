// Package model は、ジョブ(予定)と、その実行の値と規則を持つ。
// 予定から次の時刻を求める計算(日本時間、月末、毎週、cron)と、コマンドの分け方、実行の状態の判断はここにある。DB にも HTTP にも触れない。
package model

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// 予定の種類。
const (
	// KindManual は、手で「今すぐ実行」したときだけ動かす。
	KindManual = "manual"
	// KindOnce は、決めた日時に 1 回だけ動かす。
	KindOnce = "once"
	// KindHourly は、1 時間ごと(毎時 N 分)。
	KindHourly = "hourly"
	// KindDaily は、毎日(日本時間の決めた時刻)。
	KindDaily = "daily"
	// KindWeekly は、毎週(曜日と時刻)。
	KindWeekly = "weekly"
	// KindCron は、cron の書き方(分、時、日、月、曜日)。
	KindCron = "cron"
)

// Location は、予定を決める時刻帯(日本時間)。日本には夏時間が無いので、固定の +9 時間でよい(tzdata が無い環境でも動く)。
var Location = time.FixedZone("JST", 9*60*60) //nolint:gochecknoglobals // 変わらない定数の代わり(time.FixedZone は const にできない)

// MinInterval は、くり返しの予定の、実行の間隔の下限(基盤を使い切らせないため)。
const MinInterval = 5 * time.Minute

// 入力の誤り。文は利用者にそのまま見せる。
var (
	// ErrKind は、予定の種類が正しくないとき。
	ErrKind = errors.New("きっかけは manual、once、hourly、daily、weekly、cron のどれかにしてください")
	// ErrAt は、日時が正しくないとき。
	ErrAt = errors.New("日時は 2026-12-25T07:00 の形(日本時間)か、RFC 3339 で入れてください")
	// ErrPast は、決めた日時が過ぎているとき。
	ErrPast = errors.New("決めた日時が、もう過ぎています")
	// ErrMinute は、分が範囲外のとき。
	ErrMinute = errors.New("分は 0 〜 59 にしてください")
	// ErrTime は、時刻が正しくないとき。
	ErrTime = errors.New("時刻は 07:00 の形(日本時間)で入れてください")
	// ErrWeekday は、曜日が正しくないとき。
	ErrWeekday = errors.New("曜日は sun、mon、tue、wed、thu、fri、sat のどれかにしてください")
	// ErrNever は、予定がいつにもならないとき。
	ErrNever = errors.New("この予定は、いつにもなりません")
	// ErrTooOften は、くり返しの間隔が短すぎるとき。
	ErrTooOften = errors.New("くり返しの間隔は 5 分以上にしてください")
)

// ScheduleInput は、利用者が送る予定。種類に合う項目だけを使い、他は無視せずに誤りとする。
type ScheduleInput struct {
	// Kind は、予定の種類。
	Kind string
	// At は、once の日時(「2026-12-25T07:00」は日本時間、RFC 3339 も受ける)。
	At string
	// Minute は、hourly の分(毎時 N 分)。
	Minute *int
	// Time は、daily と weekly の時刻(「07:00」)。
	Time string
	// Weekday は、weekly の曜日(sun 〜 sat)。
	Weekday string
	// Cron は、cron の書き方。
	Cron string
}

// Schedule は、検証した予定。
type Schedule struct {
	// Kind は、予定の種類。
	Kind string
	// At は、once の日時。
	At time.Time
	// Hour と Minute は、hourly(Minute だけ)、daily、weekly の時刻。
	Hour   int
	Minute int
	// Weekday は、weekly の曜日。
	Weekday time.Weekday
	// Cron は、cron の書き方(前後の空白を除き、空白 1 つで区切り直したもの)。
	Cron string
}

// weekdayNames は、曜日の名前と time.Weekday の対応。
func weekdayNames() []string {
	return []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}
}

// WeekdayName は、曜日の名前(sun 〜 sat)を返す。
func WeekdayName(weekday time.Weekday) string { return weekdayNames()[int(weekday)%7] }

// parseWeekday は、曜日の名前を読む。
func parseWeekday(name string) (time.Weekday, error) {
	for index, candidate := range weekdayNames() {
		if strings.EqualFold(name, candidate) {
			return time.Weekday(index), nil
		}
	}
	return 0, ErrWeekday
}

// NewSchedule は、入力を検証して予定にする。now は、once の日時が過ぎていないかの確認に使う。
func NewSchedule(input ScheduleInput, now time.Time) (Schedule, error) {
	schedule := Schedule{Kind: input.Kind}
	switch input.Kind {
	case KindManual:
		return schedule, nil
	case KindOnce:
		return newOnce(input, now)
	case KindHourly:
		if input.Minute == nil || *input.Minute < 0 || *input.Minute > 59 {
			return Schedule{}, ErrMinute
		}
		schedule.Minute = *input.Minute
	case KindDaily, KindWeekly:
		hour, minute, timeError := parseClock(input.Time)
		if timeError != nil {
			return Schedule{}, timeError
		}
		schedule.Hour, schedule.Minute = hour, minute
		if input.Kind == KindWeekly {
			weekday, weekdayError := parseWeekday(input.Weekday)
			if weekdayError != nil {
				return Schedule{}, weekdayError
			}
			schedule.Weekday = weekday
		}
	case KindCron:
		expression, cronError := ParseCron(input.Cron)
		if cronError != nil {
			return Schedule{}, cronError
		}
		schedule.Cron = expression.String()
	default:
		return Schedule{}, ErrKind
	}
	return schedule, schedule.checkRepeat(now)
}

// newOnce は、once の予定を作る。
func newOnce(input ScheduleInput, now time.Time) (Schedule, error) {
	at, atError := ParseAt(input.At)
	if atError != nil {
		return Schedule{}, atError
	}
	if !at.After(now) {
		return Schedule{}, ErrPast
	}
	return Schedule{Kind: KindOnce, At: at}, nil
}

// ParseAt は、日時を読む。「2026-12-25T07:00」(画面の日時の入力)は日本時間として読む。
func ParseAt(text string) (time.Time, error) {
	text = strings.TrimSpace(text)
	if parsed, parseError := time.ParseInLocation("2006-01-02T15:04", text, Location); parseError == nil {
		return parsed.UTC(), nil
	}
	if parsed, parseError := time.Parse(time.RFC3339, text); parseError == nil {
		return parsed.UTC(), nil
	}
	return time.Time{}, ErrAt
}

// parseClock は、「07:00」の形の時刻を読む。
func parseClock(text string) (int, int, error) {
	parsed, parseError := time.Parse("15:04", strings.TrimSpace(text))
	if parseError != nil {
		return 0, 0, ErrTime
	}
	return parsed.Hour(), parsed.Minute(), nil
}

// checkRepeat は、くり返しの予定が、いつにもなるか、間隔が短すぎないかを確かめる。
func (schedule Schedule) checkRepeat(now time.Time) error {
	if schedule.Kind != KindCron {
		return nil
	}
	previous, found := schedule.Next(now)
	if !found {
		return ErrNever
	}
	// 先の数回分の間隔を見る(不規則な cron の、近い 2 回を見つけるため)。
	for range 200 {
		next, hasNext := schedule.Next(previous)
		if !hasNext {
			return nil
		}
		if next.Sub(previous) < MinInterval {
			return ErrTooOften
		}
		previous = next
	}
	return nil
}

// Repeats は、くり返しの予定か(実行した後も、次の予定がある種類か)。
func (schedule Schedule) Repeats() bool {
	switch schedule.Kind {
	case KindHourly, KindDaily, KindWeekly, KindCron:
		return true
	default:
		return false
	}
}

// Scheduled は、時刻で動く予定か(手で動かすだけの予定でないか)。
func (schedule Schedule) Scheduled() bool { return schedule.Kind != KindManual }

// Next は、after より後の、次の実行の時刻を返す。無ければ false(手で動かすだけ、1 回が済んだ、いつにもならない)。
// 日本時間で計算する。止まっていた間の分は、after を「今」にして呼べば、まとめずに次の 1 回だけが返る。
func (schedule Schedule) Next(after time.Time) (time.Time, bool) {
	switch schedule.Kind {
	case KindOnce:
		if schedule.At.After(after) {
			return schedule.At, true
		}
		return time.Time{}, false
	case KindHourly:
		return schedule.nextHourly(after), true
	case KindDaily:
		return schedule.nextDaily(after), true
	case KindWeekly:
		return schedule.nextWeekly(after), true
	case KindCron:
		expression, parseError := ParseCron(schedule.Cron)
		if parseError != nil {
			return time.Time{}, false
		}
		return expression.Next(after)
	default:
		return time.Time{}, false
	}
}

// nextHourly は、after より後の、毎時 N 分の時刻。
func (schedule Schedule) nextHourly(after time.Time) time.Time {
	local := after.In(Location)
	candidate := time.Date(local.Year(), local.Month(), local.Day(), local.Hour(), schedule.Minute, 0, 0, Location)
	if !candidate.After(after) {
		candidate = candidate.Add(time.Hour)
	}
	return candidate.UTC()
}

// nextDaily は、after より後の、毎日の時刻。
func (schedule Schedule) nextDaily(after time.Time) time.Time {
	local := after.In(Location)
	candidate := time.Date(local.Year(), local.Month(), local.Day(), schedule.Hour, schedule.Minute, 0, 0, Location)
	if !candidate.After(after) {
		candidate = candidate.AddDate(0, 0, 1)
	}
	return candidate.UTC()
}

// nextWeekly は、after より後の、毎週の曜日と時刻。
func (schedule Schedule) nextWeekly(after time.Time) time.Time {
	candidate := schedule.nextDaily(after).In(Location)
	for candidate.Weekday() != schedule.Weekday {
		candidate = candidate.AddDate(0, 0, 1)
	}
	return candidate.UTC()
}

// Describe は、画面に出す予定の説明(日本語)を返す。
func (schedule Schedule) Describe() string {
	switch schedule.Kind {
	case KindManual:
		return "「今すぐ実行」を押したとき"
	case KindOnce:
		return schedule.At.In(Location).Format("2006-01-02 15:04") + " に 1 回"
	case KindHourly:
		return fmt.Sprintf("毎時 %d 分", schedule.Minute)
	case KindDaily:
		return fmt.Sprintf("毎日 %02d:%02d", schedule.Hour, schedule.Minute)
	case KindWeekly:
		return fmt.Sprintf("毎週%s曜 %02d:%02d", []string{"日", "月", "火", "水", "木", "金", "土"}[schedule.Weekday], schedule.Hour, schedule.Minute)
	case KindCron:
		return "cron " + schedule.Cron
	default:
		return ""
	}
}
