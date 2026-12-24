package model

// Problem は、runtime の理由(code)を、初心者向けに直した説明(何が起きたか、考えられる理由、次にすること)。
type Problem struct {
	// Code は、runtime の理由の code(画面が判断に使う)。
	Code string `json:"code"`
	// Title は、何が起きたか。
	Title string `json:"title"`
	// Causes は、考えられる理由。
	Causes []string `json:"causes"`
	// NextSteps は、次にすること。
	NextSteps []string `json:"next_steps"`
}

// Explain は、runtime の理由の code から、初心者向けの説明を作る。知らない code は、一般的な説明にする。
func Explain(code string) Problem {
	switch code {
	case "invalid_image_name":
		return problem(code, "イメージの名前が正しくありません",
			[]string{"名前に使えない文字が入っている", "タグの書き方が違う"},
			[]string{"イメージの名前を確かめて、直して反映してください(例: nginx:1.27)"})
	case "image_pull_failed":
		return problem(code, "イメージを取ってこられませんでした",
			[]string{"イメージの名前かタグの綴りが違う", "非公開のイメージで、まだ使えない", "一時的に取得先につながらない"},
			[]string{"イメージの名前とタグを確かめてください", "少し待ってから、もう一度反映してください"})
	case "crash_loop":
		return problem(code, "起動してもすぐ終わってしまいます",
			[]string{"アプリの中でエラーが起きている", "必要な環境変数や設定ファイルが足りない", "起動コマンドが違う"},
			[]string{"ログの「ログ」タブで、最後に出ているエラーを読んでください", "環境変数と起動コマンドを見直してください"})
	case "oom_killed":
		return problem(code, "メモリが足りなくて止まりました",
			[]string{"アプリが使うメモリが、決めた大きさを超えた"},
			[]string{"「CPU とメモリ」でメモリを増やして反映してください"})
	case "quota_exceeded":
		return problem(code, "上限を超えるため、起動できません",
			[]string{"プロジェクトで使える CPU やメモリの合計を超えている"},
			[]string{"使っていないワークロードを止めるか消してください", "CPU やメモリを小さくしてください"})
	case "unschedulable":
		return problem(code, "動かす場所が見つかりません",
			[]string{"いま空いている場所に、この大きさが載らない"},
			[]string{"CPU とメモリを小さくして、もう一度反映してください", "しばらく待つと動くことがあります"})
	case "readiness_failed":
		return problem(code, "起動はしましたが、まだ受け付けられる状態になりません",
			[]string{"ポートの番号が、アプリの待っている番号と違う", "起動に時間がかかっている"},
			[]string{"ログの「listening on」などの行で、ポート番号を確かめてください", "サービスのポート番号を直して反映してください"})
	case "deploy_timeout":
		return problem(code, "決めた時間のうちに、新しい版に入れ替わりませんでした",
			[]string{"新しい版がうまく起動していない", "起動に時間がかかっている"},
			[]string{"ログを確かめてください", "前の版に戻すこともできます(「履歴」タブ)"})
	case "instances_unavailable":
		return problem(code, "動いているコンテナが、決めた台数に足りません",
			[]string{"コンテナが落ちて、立ち上げ直している"},
			[]string{"少し待ってください。直らなければログを確かめてください"})
	case "evicted":
		return problem(code, "場所の都合で、動かしていたコンテナが追い出されました",
			[]string{"一時的なディスクを使いすぎた", "動かしていた場所が止まった"},
			[]string{"残したいデータは、ボリュームに置いてください", "しばらくすると自動で立ち上がります"})
	case "create_container_config_error", "create_failed":
		return problem(code, "コンテナを作れませんでした",
			[]string{"設定ファイルやボリュームの指定に誤りがある"},
			[]string{"設定ファイルとボリュームのつなぎ先を見直してください"})
	case "migration_failed":
		return problem(code, "移行に失敗しました", []string{"内部の都合"}, []string{"しばらくしてから、もう一度試してください"})
	default:
		return problem(code, "うまく動いていません", []string{"原因を特定できませんでした"}, []string{"ログを確かめてください"})
	}
}

// problem は、説明を組み立てる。
func problem(code string, title string, causes []string, steps []string) Problem {
	return Problem{Code: code, Title: title, Causes: causes, NextSteps: steps}
}
