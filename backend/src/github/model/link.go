package model

import (
	"encoding/json"
	"time"
)

// 結び付けの状態。
const (
	// StatusBuilding は、ビルドの完了を待っている(最初のビルド)。
	StatusBuilding = "building"
	// StatusDeploying は、最初のビルドが終わり、ワークロードなどを作っている。
	StatusDeploying = "deploying"
	// StatusLive は、ワークロードを作り終えた(以降は push のたびに、イメージを入れ替える)。
	StatusLive = "live"
	// StatusFailed は、失敗した(FailedStage が、どの段階か)。
	StatusFailed = "failed"
)

// 失敗した段階。
const (
	// StageBuild は、ビルド(GitHub Actions)で失敗した。
	StageBuild = "build"
	// StageDeploy は、ワークロードなどを作る段階で失敗した。
	StageDeploy = "deploy"
)

// ビルドの状態(GitHub Actions の実行の状態を、まとめたもの)。
const (
	BuildRunning = "running"
	BuildSuccess = "success"
	BuildFailure = "failure"
)

// BuildStep は、実行の中の 1 工程(画面に「失敗した手順の名前」を出すために持つ)。
type BuildStep struct {
	// Name は、workflow に書いた工程の名前。Status は、進み具合。Conclusion は、結果。
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
}

// Run は、Actions の 1 回の実行。
type Run struct {
	// ID は、実行の番号。
	ID int64 `json:"id"`
	// Status は、queued、in_progress、completed など。Conclusion は、終わったときの success、failure など。
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	// HTMLURL は、GitHub の画面。HeadSHA は、対象のコミット。CreatedAt は、始まった日時(RFC 3339)。
	HTMLURL   string `json:"html_url"`
	HeadSHA   string `json:"head_sha"`
	CreatedAt string `json:"created_at"`
}

// BuildState は、実行の状態を、結び付けの言葉(running、success、failure)にする。
func (run Run) BuildState() string {
	if run.Status != "completed" {
		return BuildRunning
	}
	if run.Conclusion == "success" {
		return BuildSuccess
	}
	return BuildFailure
}

// Progress は、ワークロードなどを作る途中で、できたものの記録(途中で落ちても、続きから作れるように、できるたびに保存する)。
type Progress struct {
	// Volumes は、作ったボリュームの ID(置き場所のパス → ID)。
	Volumes map[string]string `json:"volumes,omitempty"`
	// SpecID は、作った spec の ID(ワークロードを作らないとき)。
	SpecID string `json:"spec_id,omitempty"`
	// WorkloadID は、作ったワークロードの ID。
	WorkloadID string `json:"workload_id,omitempty"`
	// RouteDone は、ルートを作り終えたか。
	RouteDone bool `json:"route_done,omitempty"`
}

// Link は、GitHub のリポジトリと、PaaS のワークロードの結び付け 1 つ。
type Link struct {
	// ID は、結び付けの ID。UserID と ProjectID は、持ち主と、作る先のプロジェクト。
	ID        string
	UserID    string
	ProjectID string
	// Repository は「所有者/名前」。RepositoryID は GitHub の中の番号。Branch は、ビルドするブランチ。ImageName は、イメージの名前(タグを除く)。
	Repository   string
	RepositoryID int64
	Branch       string
	ImageName    string
	// Method と Context と Dockerfile は、ビルドの方法。
	Method     BuildMethod
	Context    string
	Dockerfile string
	// SetupCiphertext は、質問の答え(暗号化)。ワークロードを作ったら空にする。
	SetupCiphertext []byte
	// WorkloadName は、作る(作った)ワークロードの名前。WorkloadID は、作ったワークロード(まだなら空)。
	WorkloadName string
	WorkloadID   string
	// SpecID は、この結び付けが新しい版を足す spec(まだなら空)。
	SpecID string
	// AutoUpdate は、push のたびにイメージを入れ替えるか。
	AutoUpdate bool
	// Status は、building、deploying、live、failed。FailedStage は、失敗した段階。Message は、利用者に見せる文。
	Status      string
	FailedStage string
	Message     string
	// BuildRequestedAt は、ビルドを頼んだ(workflow を commit した)時刻。BuildRunID 以下は、直近のビルド。
	BuildRequestedAt time.Time
	BuildRunID       int64
	BuildStatus      string
	BuildURL         string
	BuildSteps       []BuildStep
	// PullAttempts は、公開されたイメージを、取得できなかった回数。
	PullAttempts int
	// Progress は、作る途中の記録。
	Progress Progress
	// DeployedCommit は、反映した commit。
	DeployedCommit string
	// NotifiedAt は、workflow から最後に知らせが届いた時刻。CheckedAt は、最後に見回りを始めた時刻。NextCheckAt は、次に見回る時刻。
	NotifiedAt  *time.Time
	CheckedAt   *time.Time
	NextCheckAt time.Time
	// CreatedAt は、作った時刻。
	CreatedAt time.Time
}

// StartBuild は、ビルドを待つ状態にする(最初と、やり直しのとき)。
func (link *Link) StartBuild(now time.Time) {
	link.Status, link.FailedStage, link.Message = StatusBuilding, "", ""
	link.BuildRequestedAt = now
	link.BuildRunID, link.BuildStatus, link.BuildURL, link.BuildSteps, link.PullAttempts = 0, "", "", nil, 0
}

// Fail は、失敗にして、利用者に見せる文を残す。
func (link *Link) Fail(stage string, message string) {
	link.Status, link.FailedStage, link.Message = StatusFailed, stage, message
}

// GoLive は、ワークロードを作り終えた状態にする。
func (link *Link) GoLive(commit string) {
	link.Status, link.FailedStage, link.Message = StatusLive, "", ""
	link.DeployedCommit = commit
	link.SetupCiphertext = nil
}

// EncodeSteps は、工程を JSON にする。
func EncodeSteps(steps []BuildStep) ([]byte, error) {
	if steps == nil {
		steps = []BuildStep{}
	}
	return json.Marshal(steps)
}
