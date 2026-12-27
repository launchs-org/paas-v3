package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"time"

	specmodel "github.com/launchs-org/paas-v3/src/spec/model"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/github/client"
	"github.com/launchs-org/paas-v3/src/github/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

const (
	// patrolKey は、見回りを 1 つの backend だけが行うためのロックの番号。
	patrolKey = 7340031
	// tickInterval は、見回る対象を探す間隔。batchSize は、1 回に見回る数の上限。linkTimeout は、1 つの見回りにかける時間の上限。
	tickInterval = 3 * time.Second
	batchSize    = 10
	linkTimeout  = 45 * time.Second

	// 状態ごとの、次に見回るまでの時間。
	buildingInterval     = 8 * time.Second
	deployingInterval    = 5 * time.Second
	liveInterval         = 60 * time.Second
	failedBuildInterval  = 30 * time.Second
	failedDeployInterval = time.Hour
	// notifiedLiveInterval は、workflow から知らせが届く結び付けの、公開中の確認の間隔(知らせが届かないときの保険)。
	notifiedLiveInterval = 5 * time.Minute
	errorInterval        = time.Minute

	// buildStartLimit は、ビルドが始まるのを待つ時間。buildFinishLimit は、ビルドが終わるのを待つ時間。
	buildStartLimit  = 5 * time.Minute
	buildFinishLimit = time.Hour
	// clockSkew は、GitHub との時計のずれの許容。
	clockSkew = 2 * time.Minute
	// maxPullAttempts は、公開されたイメージの取得を確かめる回数。
	maxPullAttempts = 15

	// disconnectedMessage は、GitHub の接続が無いときの知らせ。
	disconnectedMessage = "GitHub の接続が切れています。つなぎ直してください。"
)

// Patrol は、結び付けを見回り、最初のビルドを待ってワークロードなどを作り、push のたびにイメージを入れ替える。
// 同時に動くのは 1 つだけ(DB のアドバイザリロックで、動かす backend を 1 つに決める)。
type Patrol struct {
	// parts は、使う部品。settings は、設定。clock は、今の時刻。
	parts    Parts
	settings Settings
	clock    func() time.Time
}

// NewPatrol は、見回りを作る。
func NewPatrol(parts Parts, settings Settings, clock func() time.Time) *Patrol {
	return &Patrol{parts: parts, settings: settings, clock: clock}
}

// Run は、context が終わるまで、見回り続ける。
func (patrol *Patrol) Run(ctx context.Context) {
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()
	for {
		if tickError := patrol.Tick(ctx); tickError != nil {
			slog.WarnContext(ctx, "GitHub 連携の見回りに失敗しました", "error", tickError.Error())
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Tick は、見回る時刻を過ぎた結び付けを、1 回ずつ進める。ロックを取れなかったら(ほかの backend が動かしているなら)、何もしない。
func (patrol *Patrol) Tick(ctx context.Context) error {
	return patrol.parts.Links.RunExclusive(ctx, patrolKey, func(ctx context.Context) error {
		links, listError := patrol.parts.Links.ListDue(ctx, patrol.clock(), batchSize)
		if listError != nil {
			return listError
		}
		// 1 つの失敗は、ほかに影響させない。
		for _, link := range links {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			patrol.check(ctx, link)
		}
		return nil
	})
}

// imageRef は、runtime に送るイメージの参照。
func (patrol *Patrol) imageRef(imageName string, commit string) string {
	if patrol.settings.ImageRef != nil {
		return patrol.settings.ImageRef(imageName, commit)
	}
	return model.ImageRef(imageName, commit)
}

// check は、結び付け 1 つを進めて、保存する。
func (patrol *Patrol) check(ctx context.Context, link model.Link) {
	ctx, cancel := context.WithTimeout(ctx, linkTimeout)
	defer cancel()
	project, projectError := patrol.parts.Projects.Get(ctx, link.UserID, link.ProjectID)
	if isStatus(projectError, 404) {
		patrol.forget(ctx, link)
		return
	}
	// 見回りを始めた時刻を残す。この後に届いた知らせは、次の回で拾う。
	checkedAt := patrol.clock()
	link.CheckedAt = &checkedAt
	keep, stepError := true, projectError
	if stepError == nil && project.Status == "deleting" {
		link.NextCheckAt = patrol.clock().Add(errorInterval)
	} else if stepError == nil {
		keep, stepError = patrol.step(ctx, &link, project.ID)
	}
	if !keep {
		return
	}
	// 一時的な失敗は、記録だけして、あとで見直す。
	if stepError != nil {
		slog.WarnContext(ctx, "GitHub 連携の結び付けを見回れませんでした", "link_id", link.ID, "status", link.Status, "error", stepError.Error())
		link.NextCheckAt = patrol.clock().Add(errorInterval)
	}
	if saveError := patrol.parts.Links.Record(context.WithoutCancel(ctx), link); saveError != nil {
		slog.ErrorContext(ctx, "GitHub 連携の結び付けを保存できませんでした", "link_id", link.ID, "error", saveError.Error())
	}
}

// step は、状態に応じて、結び付けを 1 歩進める。記録を残すか(消したら false)と、一時的な失敗のエラーを返す。
func (patrol *Patrol) step(ctx context.Context, link *model.Link, projectID string) (bool, error) {
	switch link.Status {
	case model.StatusBuilding:
		return true, patrol.checkBuild(ctx, link, projectID)
	case model.StatusFailed:
		if link.FailedStage == model.StageBuild {
			return true, patrol.checkBuild(ctx, link, projectID)
		}
		link.NextCheckAt = patrol.clock().Add(failedDeployInterval)
		return true, nil
	case model.StatusDeploying:
		return true, patrol.deploy(ctx, link, projectID)
	case model.StatusLive:
		return patrol.checkLive(ctx, link, projectID)
	default:
		link.NextCheckAt = patrol.clock().Add(errorInterval)
		return true, nil
	}
}

// isStatus は、エラーが指定の HTTP の状態のエラーか。
func isStatus(err error, status int) bool {
	apiError, ok := apperror.As(err)
	return ok && apiError.Status == status
}

// forget は、結び付けの記録を消す(プロジェクトかワークロードが消えたとき)。消せなければ、次の見回りで、もう一度消す。
func (patrol *Patrol) forget(ctx context.Context, link model.Link) {
	if deleteError := patrol.parts.Links.Delete(ctx, link.ID); deleteError != nil {
		slog.WarnContext(ctx, "結び付けの記録を消せませんでした", "link_id", link.ID, "error", deleteError.Error())
	}
}

// token は、利用者の token を返す。つないでいなければ、空(接続が切れたこととして扱う)。
func (patrol *Patrol) token(ctx context.Context, userID string) (string, error) {
	token, tokenError := patrol.parts.Connections.Token(ctx, userID)
	if isStatus(tokenError, 409) {
		return "", nil
	}
	return token, tokenError
}

// latestRun は、ビルドを頼んだあとの、最新の実行を返す(workflow がまだ無い、頼む前の実行しかない、は「まだ無い」)。
func (patrol *Patrol) latestRun(ctx context.Context, token string, link model.Link) (model.Run, bool, error) {
	runs, runsError := patrol.parts.Connections.api.Runs(ctx, token, link.Repository, link.Branch)
	if errors.Is(runsError, client.ErrNotFound) {
		return model.Run{}, false, nil
	}
	if runsError != nil || len(runs) == 0 {
		return model.Run{}, false, runsError
	}
	createdAt, parseError := time.Parse(time.RFC3339, runs[0].CreatedAt)
	if parseError != nil || createdAt.Before(link.BuildRequestedAt.Add(-clockSkew)) {
		return model.Run{}, false, nil //nolint:nilerr // 読めない日時の実行は、「まだ実行が無い」と同じに扱う
	}
	return runs[0], true, nil
}

// failedStepMessage は、失敗した工程の名前から、利用者に見せる理由を作る。
func failedStepMessage(steps []model.BuildStep) string {
	index := slices.IndexFunc(steps, func(step model.BuildStep) bool { return step.Conclusion == "failure" })
	name := ""
	if index >= 0 {
		name = steps[index].Name
	}
	switch name {
	case "build":
		return "ビルドに失敗しました。コードか Dockerfile を直して push すると、続きから進みます。"
	case "push", "login":
		return "できたイメージを公開できませんでした。同じ名前の古いパッケージが残っていないか、確かめてください。"
	}
	return "ビルドに失敗しました。GitHub のログを確かめてください。"
}

// checkBuild は、ビルドの状況を読み、成功していれば、ワークロードなどを作り始める。ビルドに失敗したあとでも、新しい実行があれば、続きから進む。
func (patrol *Patrol) checkBuild(ctx context.Context, link *model.Link, projectID string) error {
	now := patrol.clock()
	link.NextCheckAt = now.Add(buildingInterval)
	if link.Status == model.StatusFailed {
		link.NextCheckAt = now.Add(failedBuildInterval)
	}
	token, tokenError := patrol.token(ctx, link.UserID)
	if tokenError != nil {
		return tokenError
	}
	if token == "" {
		link.Fail(model.StageBuild, disconnectedMessage)
		return nil
	}
	run, found, runError := patrol.latestRun(ctx, token, *link)
	if errors.Is(runError, client.ErrUnauthorized) {
		link.Fail(model.StageBuild, disconnectedMessage)
		return nil
	}
	if runError != nil {
		return runError
	}
	if !found {
		if link.Status == model.StatusBuilding && now.Sub(link.BuildRequestedAt) > buildStartLimit {
			link.Fail(model.StageBuild, "ビルドが始まりません。リポジトリの Actions が有効になっているか、確かめてください。")
		}
		return nil
	}
	// 失敗を記録した実行は、見直さない。
	if link.Status == model.StatusFailed && run.ID == link.BuildRunID && run.BuildState() == link.BuildStatus {
		return nil
	}
	if run.ID != link.BuildRunID {
		link.PullAttempts = 0
	}
	link.BuildRunID, link.BuildStatus, link.BuildURL = run.ID, run.BuildState(), run.HTMLURL
	steps, stepsError := patrol.parts.Connections.api.Steps(ctx, token, link.Repository, run.ID)
	if stepsError != nil {
		return stepsError
	}
	link.BuildSteps = steps
	return patrol.afterRun(ctx, link, projectID, run, now)
}

// afterRun は、読んだ実行の結果に応じて、待つか、失敗にするか、作り始める。
func (patrol *Patrol) afterRun(ctx context.Context, link *model.Link, projectID string, run model.Run, now time.Time) error {
	switch link.BuildStatus {
	case model.BuildRunning:
		if now.Sub(link.BuildRequestedAt) > buildFinishLimit && link.Status == model.StatusBuilding {
			link.Fail(model.StageBuild, "ビルドが 1 時間たっても完了しません。GitHub のログを確かめてください。")
			return nil
		}
		// 失敗のあとの新しい実行は、待つ状態に戻す。
		link.Status, link.FailedStage, link.Message = model.StatusBuilding, "", ""
		link.NextCheckAt = now.Add(buildingInterval)
		return nil
	case model.BuildFailure:
		link.Fail(model.StageBuild, failedStepMessage(link.BuildSteps))
		link.NextCheckAt = now.Add(failedBuildInterval)
		return nil
	}
	// 成功。runtime が取得するときと同じ条件(認証なし)で取得できることを確かめる。
	pullable, pullError := patrol.parts.Connections.api.Pullable(ctx, link.ImageName, run.HeadSHA)
	if pullError != nil {
		return pullError
	}
	if !pullable {
		link.PullAttempts++
		if link.PullAttempts >= maxPullAttempts {
			link.Fail(model.StageBuild, "公開したイメージを取得できません。GitHub の Package の設定で、公開範囲を Public にしてから、やり直してください。")
		}
		return nil
	}
	link.Status, link.FailedStage, link.Message, link.DeployedCommit = model.StatusDeploying, "", "", run.HeadSHA
	link.NextCheckAt = now
	return patrol.deploy(ctx, link, projectID)
}

// checkLive は、新しい commit のビルドができていれば、イメージを入れ替える(自動更新がオンのときだけ)。
func (patrol *Patrol) checkLive(ctx context.Context, link *model.Link, projectID string) (bool, error) {
	link.NextCheckAt = patrol.clock().Add(liveInterval)
	if link.NotifiedAt != nil {
		link.NextCheckAt = patrol.clock().Add(notifiedLiveInterval)
	}
	// ワークロードが消されていれば、結び付けも消す。
	if link.WorkloadID == "" && link.SpecID == "" {
		patrol.forget(ctx, *link)
		return false, nil
	}
	if !link.AutoUpdate {
		link.Message = ""
		return true, nil
	}
	token, tokenError := patrol.token(ctx, link.UserID)
	if tokenError != nil {
		return true, tokenError
	}
	if token == "" {
		link.Message = disconnectedMessage
		return true, nil
	}
	run, found, runError := patrol.latestRun(ctx, token, *link)
	if errors.Is(runError, client.ErrUnauthorized) {
		link.Message = disconnectedMessage
		return true, nil
	}
	if runError != nil || !found {
		return true, runError
	}
	link.BuildRunID, link.BuildStatus, link.BuildURL = run.ID, run.BuildState(), run.HTMLURL
	switch {
	case link.BuildStatus == model.BuildRunning:
		link.Message, link.NextCheckAt = "", patrol.clock().Add(buildingInterval)
		return true, nil
	case link.BuildStatus == model.BuildFailure:
		link.Message = "新しい版のビルドに失敗しました。いまは、前の版が動いています。"
		return true, nil
	case run.HeadSHA == link.DeployedCommit:
		link.Message = ""
		return true, nil
	}
	pullable, pullError := patrol.parts.Connections.api.Pullable(ctx, link.ImageName, run.HeadSHA)
	if pullError != nil || !pullable {
		link.NextCheckAt = patrol.clock().Add(buildingInterval)
		return true, pullError
	}
	return patrol.replaceImage(ctx, link, projectID, run.HeadSHA)
}

// replaceImage は、ワークロードのイメージだけを、新しい commit のものに変えた新しい Spec を送る(2 回目からの入れ替え)。
func (patrol *Patrol) replaceImage(ctx context.Context, link *model.Link, projectID string, commit string) (bool, error) {
	mutateError := patrol.pushImage(ctx, link, projectID, patrol.imageRef(link.ImageName, commit))
	switch {
	case isStatus(mutateError, 404):
		// ワークロードが消されていた。
		patrol.forget(ctx, *link)
		return false, nil
	case mutateError == nil:
		link.DeployedCommit, link.Message = commit, ""
		return true, nil
	}
	if apiError, ok := apperror.As(mutateError); ok && apiError.Status < 500 {
		// 反映の途中などは、あとで試す。利用者に直せることなら、理由を残す。
		link.Message = "新しい版に入れ替えられませんでした。" + userMessage(mutateError)
		link.NextCheckAt = patrol.clock().Add(errorInterval)
		return true, nil
	}
	return true, mutateError
}

// pushImage は、結び付けの spec を新しいイメージにして、使っているものを入れ替える。spec が無ければ、ワークロードだけを入れ替える。
func (patrol *Patrol) pushImage(ctx context.Context, link *model.Link, projectID string, image string) error {
	if link.SpecID != "" {
		return patrol.parts.Specs.PushImage(ctx, link.UserID, projectID, link.SpecID, specmodel.Pushed{Image: image})
	}
	_, mutateError := patrol.parts.Workloads.Mutate(ctx, link.UserID, projectID, link.WorkloadID, func(spec *runtime.SpecInput) error {
		spec.Image = image
		return nil
	})
	return mutateError
}

// openSetup は、暗号化して持っている 質問の答えを開く。
func (patrol *Patrol) openSetup(link model.Link) (model.Setup, error) {
	var setup model.Setup
	if len(link.SetupCiphertext) == 0 {
		return setup, errors.New("作る内容が残っていません")
	}
	plain, openError := patrol.parts.Box.Open(link.SetupCiphertext)
	if openError != nil {
		return setup, openError
	}
	if unmarshalError := json.Unmarshal(plain, &setup); unmarshalError != nil {
		return setup, unmarshalError
	}
	return setup, nil
}

// permanent は、やり直しても同じ結果になるエラー(利用者の入力や上限に由来する 4xx)か。一時的な失敗(5xx、通信の失敗)は、次の見回りで続きから作る。
func permanent(err error) bool {
	apiError, ok := apperror.As(err)
	return ok && apiError.Status >= 400 && apiError.Status < 500 && apiError.Status != 429
}
