// Package runtime は、基盤(runtime)の API を呼ぶクライアントと、その API の値の型を持つ。
// コンテナに関わることは、すべてここを通して runtime に頼む。runtime の鍵は backend だけが持つ。
package runtime

import "time"

// Quota は、Tenant で使える上限。送るときは、決めたい項目だけを入れる。
type Quota struct {
	// CPUMillis は、CPU の確保量の合計(1000 = 1 コア)。
	CPUMillis *int `json:"cpu_millis,omitempty"`
	// MemoryMiB は、メモリの合計。
	MemoryMiB *int `json:"memory_mib,omitempty"`
	// EphemeralStorageMiB は、一時的なディスクの合計。
	EphemeralStorageMiB *int `json:"ephemeral_storage_mib,omitempty"`
	// VolumeGiB は、Volume の容量の合計。
	VolumeGiB *int `json:"volume_gib,omitempty"`
	// Workloads は、Workload の数。
	Workloads *int `json:"workloads,omitempty"`
}

// Tenant は、runtime の Tenant(画面の「プロジェクト」1 つ)。
type Tenant struct {
	// ID は、Tenant の ID。
	ID string `json:"id"`
	// Name は、表示用の名前(PaaS では、プロジェクトの ID を入れる)。
	Name string `json:"name"`
	// Status は、creating、ready、deleting。
	Status string `json:"status"`
	// Reason は、状態の理由。
	Reason *string `json:"reason"`
	// Quota は、上限。
	Quota Quota `json:"quota"`
	// CreatedAt は、作った時刻。
	CreatedAt time.Time `json:"created_at"`
}

// Reason は、Workload が思わしくない理由。
type Reason struct {
	// Code は、判断に使う、変わらない文字列。
	Code string `json:"code"`
	// Message は、runtime が付ける日本語の説明。
	Message string `json:"message"`
}

// Workload は、runtime の Workload。
type Workload struct {
	// ID と TenantID は、ID。
	ID       string `json:"id"`
	TenantID string `json:"tenant_id"`
	// Name は、Workload の名前。
	Name string `json:"name"`
	// Type は、long_running か job。
	Type string `json:"type"`
	// Count は、あるべき台数(job は nil)。
	Count *int `json:"count"`
	// SpecVersion は、今動かすべき版。
	SpecVersion int `json:"spec_version"`
	// ObservedSpecVersion は、全台への反映が終わった版(まだ無ければ nil)。
	ObservedSpecVersion *int `json:"observed_spec_version"`
	// Status は、progressing、running、degraded、stopped、succeeded、failed、deleting。
	Status string `json:"status"`
	// Reasons は、理由の一覧。
	Reasons []Reason `json:"reasons"`
	// ReadyCount は、実際に動いている数。
	ReadyCount int `json:"ready_count"`
	// InternalAddress は、クラスタの中のアドレス(ポートが無ければ nil)。
	InternalAddress *string `json:"internal_address"`
	// ExitCode と FinishedAt は、job の結果。
	ExitCode   *int       `json:"exit_code"`
	FinishedAt *time.Time `json:"finished_at"`
	// CreatedAt は、作った時刻。
	CreatedAt time.Time `json:"created_at"`
}

// CreateWorkloadRequest は、Workload を作る要求。
type CreateWorkloadRequest struct {
	// Name は、名前。
	Name string `json:"name"`
	// Type は、long_running か job。
	Type string `json:"type"`
	// Count は、台数(long_running は必須)。
	Count *int `json:"count,omitempty"`
	// Spec は、何を動かすか。
	Spec SpecInput `json:"spec"`
}

// SpecInput は、何を動かすか。他のものを参照せず、中身をすべて持つ。
type SpecInput struct {
	// Image は、イメージ。
	Image string `json:"image"`
	// Command と Args は、起動のコマンドと引数。
	Command []string `json:"command,omitempty"`
	Args    []string `json:"args,omitempty"`
	// Env は、環境変数。
	Env []EnvVarInput `json:"env,omitempty"`
	// Files は、設定ファイル。
	Files []FileInput `json:"files,omitempty"`
	// Ports は、ポート。
	Ports []Port `json:"ports,omitempty"`
	// Resources は、CPU とメモリ。
	Resources *Resources `json:"resources,omitempty"`
	// HealthCheck は、ヘルスチェック。
	HealthCheck *HealthCheck `json:"health_check,omitempty"`
	// Mounts は、ボリュームのマウント。
	Mounts []Mount `json:"mounts,omitempty"`
	// Retries と TimeoutSeconds は、job だけの項目(long_running で送ると 400)。失敗したときにやり直す回数と、実行時間の上限(秒)。
	// 0 回を送るため、ポインターにしている(省くと runtime の既定の 3 回になる)。
	Retries        *int `json:"retries,omitempty"`
	TimeoutSeconds *int `json:"timeout_seconds,omitempty"`
	// Profile は、job の Pod の権限の組(rootless_build)。PaaS の組み込みのビルドだけが使う。利用者の入力からは決して入れない。
	Profile string `json:"profile,omitempty"`
	// ImagePullAuth は、非公開のレジストリの認証情報(秘密)。PaaS は保存せず、送るときに足す。
	ImagePullAuth *ImagePullAuth `json:"image_pull_auth,omitempty"`
}

// ImagePullAuth は、イメージを取るときのユーザー名とパスワード。
type ImagePullAuth struct {
	// Username と Password は、ユーザー名とパスワード(秘密)。
	Username string `json:"username"`
	Password string `json:"password"`
}

// EnvVarInput は、環境変数 1 つ(送る形)。
type EnvVarInput struct {
	// Name と Value は、名前と値。値は必須(空の文字列は通る)。
	Name  string `json:"name"`
	Value string `json:"value"`
	// Secret が true なら、runtime は Secret に入れ、応答では値を返さない。
	Secret bool `json:"secret"`
}

// FileInput は、設定ファイル 1 つ(送る形)。
type FileInput struct {
	// Path は、コンテナの中の絶対パス。
	Path string `json:"path"`
	// Content は、中身(UTF-8)。
	Content string `json:"content"`
	// Secret は、値を返さない印。
	Secret bool `json:"secret"`
}

// Port は、ポート 1 つ。
type Port struct {
	// Name は、ポートの名前。
	Name string `json:"name"`
	// Port は、番号。
	Port int `json:"port"`
	// Protocol は、http、tcp、udp。
	Protocol string `json:"protocol"`
}

// Resources は、CPU とメモリ。
type Resources struct {
	// CPUMillis は、CPU の確保量(1000 = 1 コア)。
	CPUMillis int `json:"cpu_millis,omitempty"`
	// MemoryMiB は、メモリ。
	MemoryMiB int `json:"memory_mib,omitempty"`
	// EphemeralStorageMiB は、一時的なディスク。
	EphemeralStorageMiB int `json:"ephemeral_storage_mib,omitempty"`
}

// HealthCheck は、準備できたかの確認(readiness)と、生きているかの確認(liveness)。
type HealthCheck struct {
	// Readiness と Liveness は、片方だけでもよい。
	Readiness *Probe `json:"readiness,omitempty"`
	Liveness  *Probe `json:"liveness,omitempty"`
}

// Probe は、確認 1 つ。
type Probe struct {
	// Type は、http、tcp、command。
	Type string `json:"type"`
	// Port は、Spec の ports の名前(http と tcp)。
	Port string `json:"port,omitempty"`
	// Path は、GET するパス(http)。
	Path string `json:"path,omitempty"`
	// Command は、実行するコマンド(command)。
	Command []string `json:"command,omitempty"`
	// 以下は、確認の間隔など(省くと既定値)。
	InitialDelaySeconds *int `json:"initial_delay_seconds,omitempty"`
	PeriodSeconds       *int `json:"period_seconds,omitempty"`
	TimeoutSeconds      *int `json:"timeout_seconds,omitempty"`
	FailureThreshold    *int `json:"failure_threshold,omitempty"`
}

// Mount は、ボリュームのマウント。
type Mount struct {
	// Volume は、Volume の名前。
	Volume string `json:"volume"`
	// Path は、コンテナの中の絶対パス。
	Path string `json:"path"`
	// ReadOnly は、読み取り専用か。
	ReadOnly bool `json:"read_only,omitempty"`
}

// Spec は、runtime が返す Spec の 1 つの版。秘密の値は返らない。
type Spec struct {
	// Version は、版。
	Version int `json:"version"`
	// Image と ImageDigest は、送ったイメージと、固定した digest つきのイメージ。
	Image       string `json:"image"`
	ImageDigest string `json:"image_digest"`
	// Command と Args は、起動のコマンドと引数。
	Command []string `json:"command"`
	Args    []string `json:"args"`
	// Env と Files は、秘密の値の中身を含まない。
	Env   []EnvVarView `json:"env"`
	Files []FileView   `json:"files"`
	// Ports、Resources、HealthCheck、Mounts は、送ったとおり。
	Ports       []Port       `json:"ports"`
	Resources   *Resources   `json:"resources"`
	HealthCheck *HealthCheck `json:"health_check"`
	Mounts      []Mount      `json:"mounts"`
	// CreatedAt は、この版を作った時刻。
	CreatedAt time.Time `json:"created_at"`
}

// EnvVarView は、応答の環境変数。秘密のときは値が無い。
type EnvVarView struct {
	// Name は、名前。
	Name string `json:"name"`
	// Value は、値(秘密のときは nil)。
	Value *string `json:"value"`
	// Secret は、秘密か。
	Secret bool `json:"secret"`
}

// FileView は、応答の設定ファイル。秘密のときは中身が無い。
type FileView struct {
	// Path は、パス。
	Path string `json:"path"`
	// Content は、中身(秘密のときは nil)。
	Content *string `json:"content"`
	// Secret は、秘密か。
	Secret bool `json:"secret"`
}

// Instance は、動いているコンテナ 1 つ。
type Instance struct {
	// ID は、Pod の名前。
	ID string `json:"id"`
	// SpecVersion は、版。
	SpecVersion int `json:"spec_version"`
	// State は、starting、running、failed、terminated。
	State string `json:"state"`
	// Restarts は、自動で再起動した回数。
	Restarts int `json:"restarts"`
	// StartedAt は、始まった時刻。
	StartedAt *time.Time `json:"started_at"`
	// LastError は、失敗の理由。
	LastError *string `json:"last_error"`
}

// WorkloadEvent は、状態の変わり目の履歴 1 件。
type WorkloadEvent struct {
	// Time は、変わったことに気づいた時刻。
	Time time.Time `json:"time"`
	// PreviousStatus は、変わる前の状態。
	PreviousStatus *string `json:"previous_status"`
	// Status は、変わった後の状態。
	Status string `json:"status"`
	// ReadyCount と Count は、動いている数とあるべき数。
	ReadyCount int  `json:"ready_count"`
	Count      *int `json:"count"`
	// SpecVersion は、そのときの版。
	SpecVersion int `json:"spec_version"`
	// Reasons は、理由。
	Reasons []Reason `json:"reasons"`
}

// InstanceExit は、終わった Instance 1 件。
type InstanceExit struct {
	// Instance は、Pod の名前。
	Instance string `json:"instance"`
	// SpecVersion は、版。
	SpecVersion int `json:"spec_version"`
	// StartedAt と FinishedAt は、始まりと終わり。
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt time.Time  `json:"finished_at"`
	// ExitCode は、終了コード(分からなければ nil)。
	ExitCode *int `json:"exit_code"`
	// Reason は、終わり方。
	Reason string `json:"reason"`
}

// LogEntry は、ログ 1 行。
type LogEntry struct {
	// Partial は、続きがある行か。
	Partial bool `json:"partial"`
	// Time は、時刻。
	Time time.Time `json:"time"`
	// WorkloadID は、Tenant のログだけで返る。
	WorkloadID string `json:"workload_id,omitempty"`
	// Instance と SpecVersion は、出した Instance と版。
	Instance    string `json:"instance"`
	SpecVersion int    `json:"spec_version"`
	// Stream は、stdout か stderr。
	Stream string `json:"stream"`
	// Message は、本文。
	Message string `json:"message"`
}

// LogPage は、ログの 1 ページ。
type LogPage struct {
	// Items は、古い順のログ。
	Items []LogEntry `json:"items"`
	// NextCursor は、次の分を取るための値(最後なら nil)。
	NextCursor *string `json:"next_cursor"`
}

// LogQuery は、ログを取る条件。
type LogQuery struct {
	// Since と Until は、時刻の範囲(RFC 3339。空なら指定なし)。
	Since string
	Until string
	// Instance と Stream は、絞り込み。
	Instance string
	Stream   string
	// Limit と Cursor は、ページの区切り。
	Limit  int
	Cursor string
	// WorkloadID は、Tenant のログを 1 つの Workload に絞る。
	WorkloadID string
	// LastEventID は、追尾(SSE)をつなぎ直すとき、続きから受け取るための印(Last-Event-ID)。
	LastEventID string
}

// Volume は、runtime の Volume。
type Volume struct {
	// ID と TenantID は、ID。
	ID       string `json:"id"`
	TenantID string `json:"tenant_id"`
	// Name は、名前。
	Name string `json:"name"`
	// SizeGiB は、容量(GiB)。
	SizeGiB int `json:"size_gib"`
	// Shared は、共有か。
	Shared bool `json:"shared"`
	// Status は、creating、ready、resizing、deleting。
	Status string `json:"status"`
	// Reason は、状態の理由。
	Reason *string `json:"reason"`
	// MountedBy は、マウントしている Workload の ID。
	MountedBy []string `json:"mounted_by"`
	// CreatedAt は、作った時刻。
	CreatedAt time.Time `json:"created_at"`
}

// CreateVolumeRequest は、Volume を作る要求。
type CreateVolumeRequest struct {
	// Name は、名前。
	Name string `json:"name"`
	// SizeGiB は、容量(GiB)。
	SizeGiB int `json:"size_gib"`
	// Shared は、共有か。
	Shared bool `json:"shared"`
}

// Route は、runtime の Route(host と path に対する、Workload とポート 1 件)。
type Route struct {
	// ID と TenantID は、ID。
	ID       string `json:"id"`
	TenantID string `json:"tenant_id"`
	// Host と Path は、公開するホストとパス。
	Host string `json:"host"`
	Path string `json:"path"`
	// WorkloadID と Port は、届け先。
	WorkloadID string `json:"workload_id"`
	Port       string `json:"port"`
	// Status は、creating、ready、deleting。
	Status string `json:"status"`
	// Reason は、状態の理由。
	Reason *string `json:"reason"`
	// CreatedAt は、作った時刻。
	CreatedAt time.Time `json:"created_at"`
}

// CreateRouteRequest は、Route を作る要求。
type CreateRouteRequest struct {
	// Host と Path は、公開するホストとパス。
	Host string `json:"host"`
	Path string `json:"path"`
	// WorkloadID と Port は、届け先。
	WorkloadID string `json:"workload_id"`
	Port       string `json:"port"`
}

// UpdateRouteRequest は、Route の届け先を変える要求。
type UpdateRouteRequest struct {
	// WorkloadID と Port は、新しい届け先。
	WorkloadID string `json:"workload_id,omitempty"`
	Port       string `json:"port,omitempty"`
}
