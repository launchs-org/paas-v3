// Package model は、基盤でのビルドの登録の値と規則を持つ。
package model

import (
	"errors"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	routemodel "github.com/launchs-org/paas-v3/src/route/model"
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

// Port は、できる spec に書くサービス(ポート)。
type Port struct {
	Name     string `json:"name"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
}

// maxPorts は、1 つの登録に書けるサービスの数。
const maxPorts = 10

// portNamePattern は、サービスの名前の形。
var portNamePattern = regexp.MustCompile(`^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$`)

// Build は、ビルドの登録 1 つ。ID は、組み込みのパイプラインの ID と同じ。
type Build struct {
	// ID と ProjectID と UserID は、ID と持ち主。Name は、名前。
	ID        string
	ProjectID string
	UserID    string
	Name      string
	// Repository は「持ち主/名前」。Branch、Context、Dockerfile は、ビルドする場所。Ports は、spec に書くサービス。
	Repository string
	Branch     string
	Context    string
	Method     string
	Dockerfile string
	Ports      []Port
	// Publish は、最初にビルドできたら起動して公開するか。Alias は、そのときに足す URL の名前(空なら足さない)。
	Publish bool
	Alias   string
	// SpecID は、作った spec(まだ無ければ空)。PublishedRunID は、spec への反映を終えた(あきらめた)実行。PublishError は、反映できなかった理由。
	SpecID         string
	PublishedRunID string
	PublishError   string
	// PublishAttempts は、PublishAttemptRunID の実行の反映に失敗した回数。PublishRetryAt は、次にやり直してよい時刻。
	PublishAttempts     int
	PublishAttemptRunID string
	PublishRetryAt      time.Time
	CreatedAt           time.Time
	// RebuildVersion と RebuildCommit は、作り直している spec の版と commit(0 は無し)。PinCommit は、始める実行が取る commit。
	RebuildVersion int
	RebuildCommit  string
	PinCommit      string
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
	Ports      []Port
	Publish    bool
	Alias      string
}

// New は、入力を確かめて、既定を補った登録を作る(ID と持ち主は呼ぶ側が入れる)。
func New(input Input) (Build, error) {
	build := Build{Name: strings.TrimSpace(input.Name), Branch: strings.TrimSpace(input.Branch), Publish: input.Publish}
	matched := urlPattern.FindStringSubmatch(strings.TrimSpace(input.URL))
	if matched == nil || matched[2] == "." || matched[2] == ".." {
		return Build{}, errors.New("リポジトリの URL は https://github.com/<持ち主>/<名前> の形にしてください")
	}
	build.Repository = matched[1] + "/" + matched[2]
	if !namePattern.MatchString(build.Name) {
		return Build{}, errors.New("名前は、英小文字で始め、英小文字・数字・- の 40 文字以内にしてください(末尾に - は使えません)")
	}
	var branchError error
	if build.Branch, branchError = branchName(build.Branch); branchError != nil {
		return Build{}, branchError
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
	var portError error
	if build.Ports, portError = ports(input.Ports); portError != nil {
		return Build{}, portError
	}
	if build.Publish {
		if build.PublicPort() == "" {
			return Build{}, errors.New("公開するには、種類が http のサービスを 1 つ以上足してください")
		}
		var aliasError error
		if build.Alias, aliasError = aliasName(input.Alias); aliasError != nil {
			return Build{}, aliasError
		}
	}
	return build, nil
}

// PublicPort は、公開するサービスの名前(種類が http の最初のもの。無ければ空)。
func (build Build) PublicPort() string {
	for _, port := range build.Ports {
		if port.Protocol == "http" {
			return port.Name
		}
	}
	return ""
}

// ListenPort は、アプリに PORT で知らせる番号。Railpack が作るイメージは PORT を見て待ち受けるので、公開するサービスの番号にする。
// Dockerfile のときと、http のサービスが無いときは、知らせない。
func (build Build) ListenPort() (string, bool) {
	name := build.PublicPort()
	if build.Method != MethodRailpack || name == "" {
		return "", false
	}
	for _, port := range build.Ports {
		if port.Name == name {
			return strconv.Itoa(port.Port), true
		}
	}
	return "", false
}

// ports は、サービスの指定を確かめる(名前と番号の重複は断る)。
func ports(inputs []Port) ([]Port, error) {
	if len(inputs) > maxPorts {
		return nil, errors.New("サービスは 10 個までにしてください")
	}
	result := make([]Port, 0, len(inputs))
	names, numbers := map[string]bool{}, map[string]bool{}
	for _, port := range inputs {
		if !portNamePattern.MatchString(port.Name) || port.Port < 1 || port.Port > 65535 {
			return nil, errors.New("サービスは、英小文字で始まる名前と、1〜65535 のポートで入れてください")
		}
		if port.Protocol != "http" && port.Protocol != "tcp" && port.Protocol != "udp" {
			return nil, errors.New("通信の種類は http、tcp、udp のどれかにしてください")
		}
		// 同じ番号でも、udp と、それ以外は分けられる。
		number := strconv.Itoa(port.Port) + "/" + strconv.FormatBool(port.Protocol == "udp")
		if names[port.Name] || numbers[number] {
			return nil, errors.New("サービスの名前とポートは、重ならないようにしてください")
		}
		names[port.Name], numbers[number] = true, true
		result = append(result, port)
	}
	return result, nil
}

// branchName は、ブランチの名前を確かめる(省けば main)。
func branchName(value string) (string, error) {
	if value == "" {
		return "main", nil
	}
	if !branchPattern.MatchString(value) || strings.HasPrefix(value, "-") || strings.Contains(value, "..") {
		return "", errors.New("ブランチの名前が正しくありません")
	}
	return value, nil
}

// aliasName は、追加の名前を確かめる(空なら足さない)。後で公開するときに断られないように、登録のときに確かめる。
func aliasName(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if nameError := routemodel.ValidateName(value); nameError != nil {
		return "", nameError
	}
	return value, nil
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

// outputPattern は、push の step の output の形(digest、commit、大きさ)。大きさは、前の版の script には無い。
var outputPattern = regexp.MustCompile(`^(sha256:[0-9a-f]{64}) [0-9a-f]{40}( [0-9]+)?\s*$`)

// Digest は、push の step の output から digest を取り出す。利用者のコードが触れる領域を通るので、形を確かめる。
func Digest(output string) (string, bool) {
	matched := outputPattern.FindStringSubmatch(output)
	if matched == nil {
		return "", false
	}
	return matched[1], true
}

// Commit は、push の step の output から commit を取り出す(形が違えば空)。
func Commit(output string) string {
	if fields := strings.Fields(output); outputPattern.MatchString(output) {
		return fields[1]
	}
	return ""
}
