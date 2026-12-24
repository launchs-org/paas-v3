package model_test

import (
	"strings"
	"testing"

	"github.com/launchs-org/paas-v3/src/job/model"
)

// TestKeepTail_新しい方を残す は、行数と大きさの上限で、新しい方が残り、削ったことが分かることを確かめる。
func TestKeepTail_新しい方を残す(test *testing.T) {
	lines := []model.LogLine{{Message: "a"}, {Message: "b"}, {Message: "c"}, {Message: "d"}}
	kept, truncated := model.KeepTail(lines, 10, 100)
	if len(kept) != 4 || truncated {
		test.Fatalf("上限の中なら、そのまま残ります: %v %v", kept, truncated)
	}
	kept, truncated = model.KeepTail(lines, 2, 100)
	if len(kept) != 2 || kept[0].Message != "c" || !truncated {
		test.Fatalf("行数の上限で、新しい 2 行が残ります: %v %v", kept, truncated)
	}
	kept, truncated = model.KeepTail(lines, 10, 2)
	if len(kept) != 2 || kept[0].Message != "c" || !truncated {
		test.Fatalf("大きさの上限で、新しい方が残ります: %v %v", kept, truncated)
	}
	long := []model.LogLine{{Message: strings.Repeat("あ", 10)}}
	kept, truncated = model.KeepTail(long, 10, 7)
	if len(kept) != 1 || len(kept[0].Message) > 7 || !strings.HasSuffix(kept[0].Message, "あ") || !truncated {
		test.Fatalf("長すぎる 1 行は、後ろを、文字の途中で切らずに残します: %q %v", kept[0].Message, truncated)
	}
	if kept, _ := model.KeepTail(nil, 10, 10); len(kept) != 0 {
		test.Fatal("空のログから、行が出ました")
	}
}
