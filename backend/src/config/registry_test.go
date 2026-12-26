package config

import "testing"

// TestLoadCleanup_APIのURL は、パスなどの付いた REGISTRY_API_URL を断ることを確かめる(付くと、削除が別の所に届く)。
func TestLoadCleanup_APIのURL(test *testing.T) {
	for value, accepted := range map[string]bool{
		"": true, "http://k3s:30501": true, "https://zot.example.com/": true,
		"http://k3s:30501/zot": false, "http://k3s:30501?a=1": false, "http://k3s:30501#a": false, "http://u:p@k3s:30501": false, "k3s:30501": false,
	} {
		var problems []string
		loadCleanup(&Registry{}, value, func(_ string, fallback int) int { return fallback }, &problems)
		if (len(problems) == 0) != accepted {
			test.Errorf("%q: %v でした", value, problems)
		}
	}
}
