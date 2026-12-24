package model

import "testing"

// TestParseNetwork は、IP と CIDR の読み方(ホスト部を落とす、IPv4 にそろえる)と、誤りを確かめる。
func TestParseNetwork(test *testing.T) {
	cases := map[string]string{"203.0.113.7": "203.0.113.7/32", "203.0.113.7/24": "203.0.113.0/24", "::ffff:203.0.113.7": "203.0.113.7/32", "2001:db8::1": "2001:db8::1/128"}
	for input, want := range cases {
		prefix, parseError := ParseNetwork(input)
		if parseError != nil || prefix.String() != want {
			test.Errorf("%s: %v %v", input, prefix, parseError)
		}
	}
	for _, bad := range []string{"", "abc", "1.2.3.4/33", "1.2.3"} {
		if _, parseError := ParseNetwork(bad); parseError == nil {
			test.Errorf("%q が通りました", bad)
		}
	}
}

// TestContains は、範囲が IP を含むかの判断を確かめる。
func TestContains(test *testing.T) {
	prefix, _ := ParseNetwork("10.0.0.0/8")
	if !Contains(prefix, "10.1.2.3") || Contains(prefix, "11.0.0.1") || Contains(prefix, "bad") {
		test.Fatal("範囲の判断が違います")
	}
}

// TestQuotaOverrides は、上限の値の範囲と、全体の既定にすべての項目が要ることを確かめる。
func TestQuotaOverrides(test *testing.T) {
	over, ok := 1_000_001, 5
	if (QuotaOverrides{Projects: &over}).Validate() == nil || (QuotaOverrides{Projects: &ok}).Validate() != nil {
		test.Error("範囲の確認が違います")
	}
	if (QuotaOverrides{Projects: &ok}).ValidateDefaults() == nil {
		test.Error("足りない項目が通りました")
	}
}

// TestCursor は、続きの印が戻せることと、壊れた印を断ることを確かめる。
func TestCursor(test *testing.T) {
	parts, ok := ParseCursor(Cursor("a", "b"), 2)
	if !ok || len(parts) != 2 || parts[1] != "b" {
		test.Fatal("戻せません")
	}
	if _, ok := ParseCursor("!!", 2); ok {
		test.Error("壊れた印が通りました")
	}
	if parts, ok := ParseCursor("", 2); !ok || parts != nil {
		test.Error("空は先頭からのはずです")
	}
}
