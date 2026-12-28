package commands_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/launchs-org/paas-v3/cli/src/cli"
	"github.com/launchs-org/paas-v3/cli/src/commands"
	"github.com/launchs-org/paas-v3/cli/src/guide"
)

// TestGuideCommandsExist は、ガイドに書いたコマンドが、実際にあることを確かめる。
func TestGuideCommandsExist(test *testing.T) {
	all := commands.All("test")
	for _, text := range []string{guide.Workflows, guide.Skill} {
		for _, line := range strings.Split(text, "\n") {
			rest, found := strings.CutPrefix(strings.TrimSpace(line), "launchs ")
			if !found {
				continue
			}
			words := strings.Fields(rest)
			// 「launchs の操作は…」のような文は、コマンドの行ではない。
			if len(words) == 0 || words[0][0] >= 0x80 {
				continue
			}
			known := false
			for _, command := range all {
				name := strings.Fields(command.Name)
				if len(words) >= len(name) && strings.Join(words[:len(name)], " ") == command.Name {
					known = true
				}
			}
			if !known {
				test.Errorf("無いコマンドがガイドにあります: %s", line)
			}
		}
	}
}

func TestSkillsInstallDoesNotOverwrite(test *testing.T) {
	fake, directory := newFakeAPI(test), test.TempDir()
	if code, _, errOut := fake.launchs(test, nil, "skills", "install", "--dir", directory); code != cli.ExitOK {
		test.Fatalf("入れられるはず: %d %s", code, errOut)
	}
	path := filepath.Join(directory, "launchs", "SKILL.md")
	if writeError := os.WriteFile(path, []byte("mine"), 0o600); writeError != nil {
		test.Fatal(writeError)
	}
	if code, _, _ := fake.launchs(test, nil, "skills", "install", "--dir", directory); code != cli.ExitConflict {
		test.Fatalf("違う内容は上書きしないはず: %d", code)
	}
}
