package model

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ErrCron は、cron の書き方が正しくないときのエラーの元。
var ErrCron = errors.New("cron の書き方が正しくありません")

// cronHorizon は、次の時刻を探す先の限り(2 月 29 日だけの予定が、次のうるう年まで届くように、9 年にする)。
const cronHorizon = 9 * 366 * 24 * time.Hour

// CronExpression は、読んだ cron(分、時、日、月、曜日)。
type CronExpression struct {
	// minutes 以下は、許す値の集合(添字がそのまま値)。
	minutes  [60]bool
	hours    [24]bool
	days     [32]bool
	months   [13]bool
	weekdays [7]bool
	// dayStar と weekdayStar は、日と曜日の欄が * で始まるか。両方に値があるときは、どちらかに合えばよい(標準の cron と同じ)。
	dayStar     bool
	weekdayStar bool
	// text は、整えた元の書き方。
	text string
}

// String は、整えた cron の書き方を返す。
func (expression CronExpression) String() string { return expression.text }

// ParseCron は、5 つの欄(分 時 日 月 曜日)の cron を読む。* と範囲(1-5)と刻み(*/15、1-30/5)と列挙(1,3,5)が使える。曜日は 0 と 7 が日曜。
func ParseCron(text string) (CronExpression, error) {
	fields := strings.Fields(text)
	if len(fields) != 5 {
		return CronExpression{}, fmt.Errorf("%w: 分、時、日、月、曜日の 5 つを空白で区切ってください", ErrCron)
	}
	expression := CronExpression{text: strings.Join(fields, " "), dayStar: strings.HasPrefix(fields[2], "*"), weekdayStar: strings.HasPrefix(fields[4], "*")}
	limits := []struct {
		name     string
		low      int
		high     int
		receiver func(value int)
	}{
		{"分", 0, 59, func(value int) { expression.minutes[value] = true }},
		{"時", 0, 23, func(value int) { expression.hours[value] = true }},
		{"日", 1, 31, func(value int) { expression.days[value] = true }},
		{"月", 1, 12, func(value int) { expression.months[value] = true }},
		{"曜日", 0, 7, func(value int) { expression.weekdays[value%7] = true }},
	}
	for index, limit := range limits {
		if fieldError := parseCronField(fields[index], limit.low, limit.high, limit.receiver); fieldError != nil {
			return CronExpression{}, fmt.Errorf("%w: %s の欄(%s): %s", ErrCron, limit.name, fields[index], fieldError.Error())
		}
	}
	return expression, nil
}

// parseCronField は、cron の 1 つの欄を読み、許す値を receiver に渡す。
func parseCronField(field string, low int, high int, receive func(value int)) error {
	for _, part := range strings.Split(field, ",") {
		start, end, step, partError := parseCronPart(part, low, high)
		if partError != nil {
			return partError
		}
		for value := start; value <= end; value += step {
			receive(value)
		}
	}
	return nil
}

// parseCronPart は、列挙の 1 つ(*、5、1-5、*/15、1-30/5)を、始まりと終わりと刻みにする。
func parseCronPart(part string, low int, high int) (int, int, int, error) {
	rangePart, stepPart, hasStep := strings.Cut(part, "/")
	step := 1
	if hasStep {
		parsed, stepError := strconv.Atoi(stepPart)
		if stepError != nil || parsed < 1 {
			return 0, 0, 0, errors.New("刻みは 1 以上の整数にしてください")
		}
		step = parsed
	}
	start, end := low, high
	if rangePart != "*" {
		first, last, hasRange := strings.Cut(rangePart, "-")
		parsedStart, startError := strconv.Atoi(first)
		if startError != nil {
			return 0, 0, 0, errors.New("数字と * と - と , と / だけが使えます")
		}
		start, end = parsedStart, parsedStart
		if hasRange {
			parsedEnd, endError := strconv.Atoi(last)
			if endError != nil {
				return 0, 0, 0, errors.New("範囲の終わりが数字ではありません")
			}
			end = parsedEnd
		} else if hasStep {
			end = high
		}
	}
	if start < low || end > high || start > end {
		return 0, 0, 0, fmt.Errorf("%d 〜 %d の範囲で入れてください", low, high)
	}
	return start, end, step, nil
}

// dayMatches は、日付が、日の欄と曜日の欄に合うか。
func (expression CronExpression) dayMatches(day time.Time) bool {
	dayOK := expression.days[day.Day()]
	weekdayOK := expression.weekdays[int(day.Weekday())]
	if expression.dayStar || expression.weekdayStar {
		return dayOK && weekdayOK
	}
	return dayOK || weekdayOK
}

// Next は、after より後の、最初の合う時刻(日本時間で計算)を返す。先の限りまでに無ければ false。
// 1 分ずつ進めず、合わない月、日、時、分を、まとめて飛ばして探す。
func (expression CronExpression) Next(after time.Time) (time.Time, bool) {
	current := after.In(Location).Truncate(time.Minute).Add(time.Minute)
	limit := after.Add(cronHorizon)
	for current.Before(limit) {
		switch {
		case !expression.months[int(current.Month())]:
			current = time.Date(current.Year(), current.Month()+1, 1, 0, 0, 0, 0, Location)
		case !expression.dayMatches(current):
			current = time.Date(current.Year(), current.Month(), current.Day()+1, 0, 0, 0, 0, Location)
		case !expression.hours[current.Hour()]:
			current = time.Date(current.Year(), current.Month(), current.Day(), current.Hour()+1, 0, 0, 0, Location)
		case !expression.minutes[current.Minute()]:
			current = current.Add(time.Minute)
		default:
			return current.UTC(), true
		}
	}
	return time.Time{}, false
}
