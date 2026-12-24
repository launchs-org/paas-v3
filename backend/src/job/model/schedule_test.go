package model_test

import (
	"errors"
	"testing"
	"time"

	"github.com/launchs-org/paas-v3/src/job/model"
)

// jst は、日本時間の時刻を UTC にして返す(テストの期待値を読みやすくするため)。
func jst(year int, month time.Month, day int, hour int, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, model.Location).UTC()
}

// minute は、分の入力を作る。
func minute(value int) *int { return &value }

// TestNext_日本時間で次の時刻を求める は、毎時、毎日、毎週、1 回、cron の次の時刻を、日本時間の境目(日、月、年、うるう年)をまたいで確かめる。
func TestNext_日本時間で次の時刻を求める(test *testing.T) {
	now := jst(2026, 12, 24, 12, 0)
	cases := []struct {
		name  string
		input model.ScheduleInput
		after time.Time
		want  time.Time
	}{
		{"毎時 15 分(まだ来ていない)", model.ScheduleInput{Kind: "hourly", Minute: minute(15)}, jst(2026, 12, 25, 10, 10), jst(2026, 12, 25, 10, 15)},
		{"毎時 15 分(ちょうど今は含まない)", model.ScheduleInput{Kind: "hourly", Minute: minute(15)}, jst(2026, 12, 25, 10, 15), jst(2026, 12, 25, 11, 15)},
		{"毎時は日をまたぐ", model.ScheduleInput{Kind: "hourly", Minute: minute(0)}, jst(2026, 12, 25, 23, 30), jst(2026, 12, 26, 0, 0)},
		{"毎日 07:00(朝より前)", model.ScheduleInput{Kind: "daily", Time: "07:00"}, jst(2026, 12, 25, 6, 0), jst(2026, 12, 25, 7, 0)},
		{"毎日 07:00(ちょうど今は含まない)", model.ScheduleInput{Kind: "daily", Time: "07:00"}, jst(2026, 12, 25, 7, 0), jst(2026, 12, 26, 7, 0)},
		{"毎日 07:00 は UTC では前の日の 22:00", model.ScheduleInput{Kind: "daily", Time: "07:00"}, time.Date(2026, 12, 24, 21, 0, 0, 0, time.UTC), time.Date(2026, 12, 24, 22, 0, 0, 0, time.UTC)},
		{"毎日 00:30 は月末を越える", model.ScheduleInput{Kind: "daily", Time: "00:30"}, jst(2026, 12, 31, 23, 59), jst(2027, 1, 1, 0, 30)},
		{"毎日は 2 月末の次が 3 月 1 日", model.ScheduleInput{Kind: "daily", Time: "09:00"}, jst(2027, 2, 28, 9, 0), jst(2027, 3, 1, 9, 0)},
		{"毎日は、うるう年の 2 月 29 日がある", model.ScheduleInput{Kind: "daily", Time: "09:00"}, jst(2028, 2, 28, 9, 0), jst(2028, 2, 29, 9, 0)},
		{"毎週月曜 09:00(金曜から)", model.ScheduleInput{Kind: "weekly", Weekday: "mon", Time: "09:00"}, jst(2026, 12, 25, 12, 0), jst(2026, 12, 28, 9, 0)},
		{"毎週月曜 09:00(月曜の朝より前)", model.ScheduleInput{Kind: "weekly", Weekday: "mon", Time: "09:00"}, jst(2026, 12, 28, 8, 0), jst(2026, 12, 28, 9, 0)},
		{"毎週月曜 09:00(月曜の朝を過ぎた)", model.ScheduleInput{Kind: "weekly", Weekday: "mon", Time: "09:00"}, jst(2026, 12, 28, 9, 30), jst(2027, 1, 4, 9, 0)},
		{"毎週日曜は年をまたぐ", model.ScheduleInput{Kind: "weekly", Weekday: "sun", Time: "23:00"}, jst(2026, 12, 27, 23, 0), jst(2027, 1, 3, 23, 0)},
		{"1 回(まだ先)", model.ScheduleInput{Kind: "once", At: "2026-12-25T07:00"}, jst(2026, 12, 24, 12, 0), jst(2026, 12, 25, 7, 0)},
		{"cron: 平日の 9 時から 17 時の 15 分ごと(土曜から月曜へ)", model.ScheduleInput{Kind: "cron", Cron: "*/15 9-17 * * 1-5"}, jst(2026, 12, 26, 12, 0), jst(2026, 12, 28, 9, 0)},
		{"cron: 毎月 31 日は 2 月と 4 月を飛ばす", model.ScheduleInput{Kind: "cron", Cron: "0 0 31 * *"}, jst(2027, 1, 31, 0, 0), jst(2027, 3, 31, 0, 0)},
		{"cron: 2 月 29 日は次のうるう年まで", model.ScheduleInput{Kind: "cron", Cron: "0 0 29 2 *"}, jst(2026, 3, 1, 0, 0), jst(2028, 2, 29, 0, 0)},
		{"cron: 日と曜日の両方を書くと、どちらかに合えばよい", model.ScheduleInput{Kind: "cron", Cron: "0 0 13 * 5"}, jst(2026, 12, 1, 0, 0), jst(2026, 12, 4, 0, 0)},
		{"cron: 日曜は 0 でも 7 でもよい", model.ScheduleInput{Kind: "cron", Cron: "30 8 * * 7"}, jst(2026, 12, 25, 0, 0), jst(2026, 12, 27, 8, 30)},
		{"cron: 列挙と刻み", model.ScheduleInput{Kind: "cron", Cron: "0,30 */6 * * *"}, jst(2026, 12, 25, 6, 30), jst(2026, 12, 25, 12, 0)},
		{"cron: 年末の 12 月 31 日 23:55 の次は年明け", model.ScheduleInput{Kind: "cron", Cron: "55 23 31 12 *"}, jst(2026, 12, 31, 23, 55), jst(2027, 12, 31, 23, 55)},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			schedule, scheduleError := model.NewSchedule(testCase.input, now)
			if scheduleError != nil {
				test.Fatalf("予定を作れません: %v", scheduleError)
			}
			got, found := schedule.Next(testCase.after)
			if !found || !got.Equal(testCase.want) {
				test.Fatalf("次の時刻が違います: 期待 %s、結果 %s(見つかったか %v)", testCase.want.In(model.Location), got.In(model.Location), found)
			}
		})
	}
}

// TestNext_次の時刻が無い場合 は、手で動かすだけの予定と、済んだ 1 回の予定に、次の時刻が無いことを確かめる。
func TestNext_次の時刻が無い場合(test *testing.T) {
	now := jst(2026, 12, 24, 12, 0)
	manual, _ := model.NewSchedule(model.ScheduleInput{Kind: "manual"}, now)
	if _, found := manual.Next(now); found {
		test.Fatal("手で動かすだけの予定に、次の時刻があります")
	}
	once, _ := model.NewSchedule(model.ScheduleInput{Kind: "once", At: "2026-12-25T07:00"}, now)
	if _, found := once.Next(jst(2026, 12, 25, 7, 0)); found {
		test.Fatal("済んだ 1 回の予定に、次の時刻があります")
	}
}

// TestNewSchedule_入力の誤りは断る は、入力の誤りと、いつにもならない cron と、短すぎる間隔を断ることを確かめる。
func TestNewSchedule_入力の誤りは断る(test *testing.T) {
	now := jst(2026, 12, 24, 12, 0)
	cases := []struct {
		name  string
		input model.ScheduleInput
		want  error
	}{
		{"知らない種類", model.ScheduleInput{Kind: "monthly"}, model.ErrKind},
		{"空の種類", model.ScheduleInput{}, model.ErrKind},
		{"日時の形が違う", model.ScheduleInput{Kind: "once", At: "あした"}, model.ErrAt},
		{"過ぎた日時", model.ScheduleInput{Kind: "once", At: "2026-12-24T11:59"}, model.ErrPast},
		{"ちょうど今の日時", model.ScheduleInput{Kind: "once", At: "2026-12-24T12:00"}, model.ErrPast},
		{"分が無い", model.ScheduleInput{Kind: "hourly"}, model.ErrMinute},
		{"分が範囲外", model.ScheduleInput{Kind: "hourly", Minute: minute(60)}, model.ErrMinute},
		{"時刻の形が違う", model.ScheduleInput{Kind: "daily", Time: "7時"}, model.ErrTime},
		{"時刻が範囲外", model.ScheduleInput{Kind: "daily", Time: "24:00"}, model.ErrTime},
		{"曜日が違う", model.ScheduleInput{Kind: "weekly", Time: "07:00", Weekday: "月"}, model.ErrWeekday},
		{"cron の欄が足りない", model.ScheduleInput{Kind: "cron", Cron: "0 7 * *"}, model.ErrCron},
		{"cron の値が範囲外", model.ScheduleInput{Kind: "cron", Cron: "60 7 * * *"}, model.ErrCron},
		{"cron の文字が違う", model.ScheduleInput{Kind: "cron", Cron: "0 7 * * mon"}, model.ErrCron},
		{"cron の刻みが 0", model.ScheduleInput{Kind: "cron", Cron: "*/0 7 * * *"}, model.ErrCron},
		{"cron の範囲が逆", model.ScheduleInput{Kind: "cron", Cron: "0 20-7 * * *"}, model.ErrCron},
		{"いつにもならない cron", model.ScheduleInput{Kind: "cron", Cron: "0 0 31 2 *"}, model.ErrNever},
		{"毎分は短すぎる", model.ScheduleInput{Kind: "cron", Cron: "* * * * *"}, model.ErrTooOften},
		{"4 分ごとは短すぎる", model.ScheduleInput{Kind: "cron", Cron: "*/4 * * * *"}, model.ErrTooOften},
		{"近い 2 回がある不規則な cron は短すぎる", model.ScheduleInput{Kind: "cron", Cron: "0,2 * * * *"}, model.ErrTooOften},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if _, scheduleError := model.NewSchedule(testCase.input, now); !errors.Is(scheduleError, testCase.want) {
				test.Fatalf("期待したエラーになりません: 期待 %v、結果 %v", testCase.want, scheduleError)
			}
		})
	}
	if _, scheduleError := model.NewSchedule(model.ScheduleInput{Kind: "cron", Cron: "*/5 * * * *"}, now); scheduleError != nil {
		test.Fatalf("5 分ごとは通るはずです: %v", scheduleError)
	}
}

// TestParseAt_日時の読み方 は、画面の日時が日本時間として読まれ、RFC 3339 の時差も尊重されることを確かめる。
func TestParseAt_日時の読み方(test *testing.T) {
	local, localError := model.ParseAt("2026-12-25T07:00")
	if localError != nil || !local.Equal(time.Date(2026, 12, 24, 22, 0, 0, 0, time.UTC)) {
		test.Fatalf("日本時間として読めていません: %v %v", local, localError)
	}
	zoned, zonedError := model.ParseAt("2026-12-25T07:00:00Z")
	if zonedError != nil || !zoned.Equal(time.Date(2026, 12, 25, 7, 0, 0, 0, time.UTC)) {
		test.Fatalf("RFC 3339 を読めていません: %v %v", zoned, zonedError)
	}
}

// TestDescribe_予定の説明 は、画面に出す説明の文を確かめる。
func TestDescribe_予定の説明(test *testing.T) {
	now := jst(2026, 12, 24, 12, 0)
	cases := map[string]model.ScheduleInput{
		"毎時 5 分":                 {Kind: "hourly", Minute: minute(5)},
		"毎日 07:00":               {Kind: "daily", Time: "7:00"},
		"毎週月曜 09:30":             {Kind: "weekly", Weekday: "mon", Time: "09:30"},
		"2026-12-25 07:00 に 1 回": {Kind: "once", At: "2026-12-25T07:00"},
		"cron 0 7 * * 1-5":       {Kind: "cron", Cron: "0  7 * * 1-5"},
	}
	for want, input := range cases {
		schedule, scheduleError := model.NewSchedule(input, now)
		if scheduleError != nil {
			test.Fatalf("%s: %v", want, scheduleError)
		}
		if got := schedule.Describe(); got != want {
			test.Errorf("説明が違います: 期待 %q、結果 %q", want, got)
		}
	}
}
