package model

import (
	"regexp"
	"strings"
)

// ActionsClaims は、確かめ終えた GitHub Actions の OIDC token から使う内容。
type ActionsClaims struct {
	// RepositoryID は、実行したリポジトリの GitHub の中の番号。
	RepositoryID int64
	// WorkflowRef は、実行した workflow の「所有者/名前/パス@ref」。
	WorkflowRef string
	// Ref は、実行したブランチ(refs/heads/<名前>)。
	Ref string
}

// ManagedBranch は、この PaaS(instanceID)が差し込んだ workflow から実行されたときの、そのブランチを返す。
// workflow のファイル名、workflow の ref、実行の ref のすべてが、同じブランチを指すものだけを認める(ほかの workflow、ほかのブランチの知らせを断るため)。
func (claims ActionsClaims) ManagedBranch(instanceID string) (string, bool) {
	pattern := regexp.MustCompile(`^[^/@]+/[^/@]+/` + regexp.QuoteMeta(WorkflowPath(instanceID)) + `$`)
	path, workflowRef, found := strings.Cut(claims.WorkflowRef, "@")
	if !found || !pattern.MatchString(path) {
		return "", false
	}
	branch, isBranch := strings.CutPrefix(workflowRef, "refs/heads/")
	if !isBranch || branch == "" || claims.Ref != workflowRef {
		return "", false
	}
	return branch, true
}
