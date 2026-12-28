package commands

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/launchs-org/paas-v3/cli/src/cli"
	"github.com/launchs-org/paas-v3/cli/src/guide"
)

// skillFiles は、スキルとして置くファイル(置き場からの相対パスと中身)。
func skillFiles() map[string]string {
	return map[string]string{
		filepath.Join("launchs", "SKILL.md"):                         guide.Skill,
		filepath.Join("launchs", "references", "workflows.md"):       guide.Workflows,
		filepath.Join("launchs", "references", "troubleshooting.md"): guide.Troubleshooting,
	}
}

// guideCommands は、使い方とスキルのコマンド。
func guideCommands() []cli.Command {
	scope := []cli.Flag{
		{Name: "scope", Value: "user|project", Help: "置き場(既定 user は ~/.claude/skills、project は ./.claude/skills)"},
		{Name: "dir", Value: "フォルダ", Help: "置き場を直接指定する"},
	}
	return []cli.Command{
		{Name: "guide", Args: "[agent|workflows|troubleshooting]", Summary: "AI 向けの使い方", Run: showGuide},
		{Name: "skills install", Summary: "Claude Code のスキルを入れる", Flags: append([]cli.Flag{{Name: "force", Help: "内容の違うファイルを上書きする"}}, scope...), Run: installSkills},
		{Name: "skills uninstall", Summary: "入れたスキルを消す", Flags: scope, Run: uninstallSkills},
		{Name: "skills show", Summary: "入れるスキルの中身を見る", Run: func(run *cli.Run) error {
			return run.Print(map[string]any{"content": guide.Skill}, func(out io.Writer) { _, _ = fmt.Fprint(out, guide.Skill) })
		}},
	}
}

// showGuide は、ガイドを出す。名前を省くと全部。
func showGuide(run *cli.Run) error {
	pages := map[string]string{"agent": guide.Skill, "workflows": guide.Workflows, "troubleshooting": guide.Troubleshooting}
	text := guide.Skill + "\n" + guide.Workflows + "\n" + guide.Troubleshooting
	if len(run.Args) > 0 {
		page, found := pages[run.Args[0]]
		if !found {
			return cli.Usage("ガイドは agent、workflows、troubleshooting です")
		}
		text = page
	}
	return run.Print(map[string]any{"content": text}, func(out io.Writer) { _, _ = fmt.Fprint(out, text) })
}

// skillDirectory は、スキルの置き場を返す。
func skillDirectory(run *cli.Run) (string, error) {
	if run.Has("dir") {
		return run.String("dir"), nil
	}
	switch run.String("scope") {
	case "project":
		return filepath.Join(".claude", "skills"), nil
	case "", "user":
		home, homeError := os.UserHomeDir()
		if homeError != nil {
			return "", cli.Usage("ホームの場所が分かりません。--dir で指定してください")
		}
		return filepath.Join(home, ".claude", "skills"), nil
	default:
		return "", cli.Usage("--scope は user か project です")
	}
}

// installSkills は、スキルを置く。内容の違うファイルは、--force が無ければ上書きしない。
func installSkills(run *cli.Run) error {
	directory, directoryError := skillDirectory(run)
	if directoryError != nil {
		return directoryError
	}
	files := skillFiles()
	// 途中まで置いて止まらないように、先に全部を確かめる。
	for name, content := range files {
		existing, readError := os.ReadFile(filepath.Join(directory, name)) //nolint:gosec // 利用者が指定した置き場
		if readError == nil && string(existing) != content && !run.Has("force") {
			return cli.Fail(cli.ExitConflict, "exists", "内容の違うスキルがあります: %s(上書きするなら --force)", filepath.Join(directory, name))
		}
	}
	for name, content := range files {
		path := filepath.Join(directory, name)
		if mkdirError := os.MkdirAll(filepath.Dir(path), 0o750); mkdirError != nil {
			return cli.Fail(cli.ExitFailed, "error", "置き場を作れません: %s", filepath.Dir(path))
		}
		if writeError := os.WriteFile(path, []byte(content), 0o600); writeError != nil {
			return cli.Fail(cli.ExitFailed, "error", "書けません: %s", path)
		}
	}
	return run.Done("スキルを入れました: %s。Claude Code を開き直してください", filepath.Join(directory, "launchs"))
}

// uninstallSkills は、このコマンドが置くファイルだけを消す(利用者が足したものは残す)。
func uninstallSkills(run *cli.Run) error {
	directory, directoryError := skillDirectory(run)
	if directoryError != nil {
		return directoryError
	}
	for name := range skillFiles() {
		_ = os.Remove(filepath.Join(directory, name))
	}
	// 空になったフォルダだけが消える。
	_ = os.Remove(filepath.Join(directory, "launchs", "references"))
	_ = os.Remove(filepath.Join(directory, "launchs"))
	return run.Done("スキルを消しました")
}
