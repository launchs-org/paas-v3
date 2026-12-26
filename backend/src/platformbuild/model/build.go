// Package model は、基盤でのビルドの登録の値と規則を持つ。
package model

import (
	"errors"
	"path"
	"regexp"
	"strings"
	"time"
)

// namePattern は、登録の名前(パイプラインと spec の名前になる)の形。
var namePattern = regexp.MustCompile(`^[a-z]([-a-z0-9]{0,38}[a-z0-9])?$`)

// urlPattern は、受け付けるリポジトリの URL。GitHub の公開の URL だけ(任意の宛先を、ビルドの job に取りに行かせない)。
var urlPattern = regexp.MustCompile(`^https://github\.com/([A-Za-z0-9][A-Za-z0-9-]{0,38})/([A-Za-z0-9._-]{1,100}?)(\.git)?/?$`)

// branchPattern と pathPattern は、ブランチと、フォルダと Dockerfile のパスに使える文字。
var (
	branchPattern = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,200}$`)
	pathPattern   = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,300}$`)
)

// MethodDockerfile と MethodRailpack は、組み立て方(利用者が選ぶ)。
const (
	// MethodDockerfile は、リポジトリの Dockerfile でビルドする。
	MethodDockerfile = "dockerfile"
	// MethodRailpack は、Railpack がソースを調べて、組み立て方を決める。
	MethodRailpack = "railpack"
)

// StepFetch、StepPlan、StepBuild、StepPush は、ビルドの step の名前。StepPlan は、Railpack のときだけ。
const (
	StepFetch = "fetch"
	StepPlan  = "plan"
	StepBuild = "build"
	StepPush  = "push"
)

// Build は、ビルドの登録 1 つ。ID は、組み込みのパイプラインの ID と同じ。
type Build struct {
	// ID と ProjectID と UserID は、ID と持ち主。Name は、名前。
	ID        string
	ProjectID string
	UserID    string
	Name      string
	// Repository は「持ち主/名前」。Branch、Context、Dockerfile は、ビルドする場所。Port は、spec に書くポート(0 は書かない)。
	Repository string
	Branch     string
	Context    string
	Method     string
	Dockerfile string
	Port       int
	// SpecID は、作った spec(まだ無ければ空)。PublishedRunID は、spec への反映を終えた(あきらめた)実行。PublishError は、反映できなかった理由。
	SpecID         string
	PublishedRunID string
	PublishError   string
	// PublishAttempts は、PublishAttemptRunID の実行の反映に失敗した回数。PublishRetryAt は、次にやり直してよい時刻。
	PublishAttempts     int
	PublishAttemptRunID string
	PublishRetryAt      time.Time
	CreatedAt           time.Time
}

// 反映のやり直しの決まり。
const (
	// MaxPublishAttempts は、1 回の実行の反映を試す回数の上限。
	MaxPublishAttempts = 5
	// publishRetryDelay は、最初にやり直すまでの時間。失敗のたびに 2 倍にする。
	publishRetryDelay = 30 * time.Second
)

// FailPublish は、実行の反映の失敗を記録する。回数が上限に達したら、その実行はあきらめて、反映を終えた扱いにする。
func (build *Build) FailPublish(runID string, reason string, now time.Time) {
	if build.PublishAttemptRunID != runID {
		build.PublishAttemptRunID, build.PublishAttempts = runID, 0
	}
	build.PublishAttempts++
	if build.PublishAttempts >= MaxPublishAttempts {
		build.PublishedRunID = runID
		build.PublishError = reason + "(何度か試しましたが、あきらめました。もう一度ビルドしてください)"
		return
	}
	build.PublishRetryAt = now.Add(publishRetryDelay << (build.PublishAttempts - 1))
	build.PublishError = reason + "(時間をおいて、自動でやり直します)"
}

// CloneURL は、リポジトリを取る URL。
func (build Build) CloneURL() string { return "https://github.com/" + build.Repository + ".git" }

// Input は、登録の入力。
type Input struct {
	Name       string
	URL        string
	Branch     string
	Context    string
	Method     string
	Dockerfile string
	Port       int
}

// New は、入力を確かめて、既定を補った登録を作る(ID と持ち主は呼ぶ側が入れる)。
func New(input Input) (Build, error) {
	build := Build{Name: strings.TrimSpace(input.Name), Branch: strings.TrimSpace(input.Branch), Port: input.Port}
	matched := urlPattern.FindStringSubmatch(strings.TrimSpace(input.URL))
	if matched == nil || matched[2] == "." || matched[2] == ".." {
		return Build{}, errors.New("リポジトリの URL は https://github.com/<持ち主>/<名前> の形にしてください")
	}
	build.Repository = matched[1] + "/" + matched[2]
	if !namePattern.MatchString(build.Name) {
		return Build{}, errors.New("名前は、英小文字で始め、英小文字・数字・- の 40 文字以内にしてください(末尾に - は使えません)")
	}
	if build.Branch == "" {
		build.Branch = "main"
	}
	if !branchPattern.MatchString(build.Branch) || strings.HasPrefix(build.Branch, "-") || strings.Contains(build.Branch, "..") {
		return Build{}, errors.New("ブランチの名前が正しくありません")
	}
	var pathError error
	if build.Context, pathError = relativePath(input.Context, "."); pathError != nil {
		return Build{}, errors.New("フォルダは、リポジトリの中の相対パスにしてください")
	}
	var methodError error
	if build.Method, methodError = method(input.Method); methodError != nil {
		return Build{}, methodError
	}
	if build.Dockerfile, pathError = dockerfilePath(build.Method, input.Dockerfile); pathError != nil {
		return Build{}, pathError
	}
	if build.Port < 0 || build.Port > 65535 {
		return Build{}, errors.New("ポートは 1〜65535 にしてください")
	}
	return build, nil
}

// method は、組み立て方を確かめる(省けば Dockerfile)。
func method(value string) (string, error) {
	switch value {
	case "":
		return MethodDockerfile, nil
	case MethodDockerfile, MethodRailpack:
		return value, nil
	}
	return "", errors.New("組み立て方は dockerfile か railpack にしてください")
}

// dockerfilePath は、Dockerfile の場所を整える。Railpack は Dockerfile を使わないので、送られた値は見ない。
func dockerfilePath(method string, value string) (string, error) {
	if method == MethodRailpack {
		value = ""
	}
	cleaned, pathError := relativePath(value, "Dockerfile")
	if pathError != nil || cleaned == "." {
		return "", errors.New("Dockerfile の場所は、リポジトリの中の相対パスにしてください")
	}
	return cleaned, nil
}

// relativePath は、リポジトリの中の相対パスを整える(外を指すものは断る)。
func relativePath(value string, fallback string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, nil
	}
	cleaned := path.Clean(value)
	if !pathPattern.MatchString(value) || path.IsAbs(cleaned) || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "-") {
		return "", errors.New("パスが正しくありません")
	}
	return cleaned, nil
}

// outputPattern は、push の step の output の形(digest と commit)。
var outputPattern = regexp.MustCompile(`^(sha256:[0-9a-f]{64}) [0-9a-f]{40}\s*$`)

// Digest は、push の step の output から digest を取り出す。利用者のコードが触れる領域を通るので、形を確かめる。
func Digest(output string) (string, bool) {
	matched := outputPattern.FindStringSubmatch(output)
	if matched == nil {
		return "", false
	}
	return matched[1], true
}
