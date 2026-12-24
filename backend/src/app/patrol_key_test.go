package app_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// 見回りのロックの番号が重なると、片方の見回りがもう片方を止めてしまう。機能ごとに別々に決めるので、ここで重なりを見つける。
func TestPatrolKeys_AreUnique(test *testing.T) {
	pattern := regexp.MustCompile(`(?m)^(?:const\s+|\s+)patrolKey\s*=\s*(\d+)`)
	owners := map[string]string{}
	walkError := filepath.WalkDir("..", func(path string, entry fs.DirEntry, entryError error) error {
		if entryError != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return entryError
		}
		content, readError := os.ReadFile(path) //nolint:gosec // このリポジトリのソースだけを読むテストのため
		if readError != nil {
			return readError
		}
		for _, match := range pattern.FindAllStringSubmatch(string(content), -1) {
			if owner, taken := owners[match[1]]; taken {
				test.Errorf("ロックの番号 %s が、%s と %s で重なっています", match[1], owner, path)
			}
			owners[match[1]] = path
		}
		return nil
	})
	if walkError != nil {
		test.Fatal(walkError)
	}
	if len(owners) < 3 {
		test.Fatalf("見回りの番号を 3 つ以上見つけるはずが、%d 個です(探し方が古い)", len(owners))
	}
}
