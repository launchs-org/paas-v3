package client_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/launchs-org/paas-v3/githubfake"
	"github.com/launchs-org/paas-v3/src/github/client"
)

const testAudience = "https://paas.example.com"

func TestActionsVerifier(test *testing.T) {
	fake := githubfake.New("id", "secret")
	defer fake.Close()
	now := time.Now()
	verifier := client.NewActionsVerifier(testAudience, fake.JWKSURL(), func() time.Time { return now })
	good := githubfake.ActionsClaims{Audience: testAudience, RepositoryID: 77, WorkflowRef: "o/r/.github/workflows/x-launchs.yml@refs/heads/main", Ref: "refs/heads/main", Expires: now.Add(5 * time.Minute)}
	cases := []struct {
		name  string
		token func() string
		valid bool
	}{
		{"正しい token", func() string { return fake.SignToken(good) }, true},
		{"偽の署名(別の鍵)", func() string { return fake.SignTokenWithOtherKey(good) }, false},
		{"別の宛先", func() string {
			claims := good
			claims.Audience = "https://evil.example.com"
			return fake.SignToken(claims)
		}, false},
		{"期限切れ", func() string {
			claims := good
			claims.Expires = now.Add(-10 * time.Minute)
			return fake.SignToken(claims)
		}, false},
		{"別の発行者", func() string {
			claims := good
			claims.Issuer = "https://evil.example.com"
			return fake.SignToken(claims)
		}, false},
		{"token ではない文字列", func() string { return "abc.def.ghi" }, false},
		{"空", func() string { return "" }, false},
		{"署名を削った token", func() string {
			parts := strings.Split(fake.SignToken(good), ".")
			return parts[0] + "." + parts[1] + "."
		}, false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			claims, verifyError := verifier.Verify(context.Background(), testCase.token())
			if testCase.valid {
				if verifyError != nil || claims.RepositoryID != 77 || claims.Ref != "refs/heads/main" {
					test.Fatalf("認められるはずです: %v %+v", verifyError, claims)
				}
				return
			}
			if !errors.Is(verifyError, client.ErrInvalidActionsToken) {
				test.Fatalf("断るはずです: %v", verifyError)
			}
		})
	}
}

func TestActionsVerifierWithoutAudience(test *testing.T) {
	fake := githubfake.New("id", "secret")
	defer fake.Close()
	verifier := client.NewActionsVerifier("", fake.JWKSURL(), time.Now)
	token := fake.SignToken(githubfake.ActionsClaims{Audience: "", RepositoryID: 1, Expires: time.Now().Add(time.Minute)})
	if _, verifyError := verifier.Verify(context.Background(), token); !errors.Is(verifyError, client.ErrInvalidActionsToken) {
		test.Fatalf("宛先が決まっていなければ、すべて断ります: %v", verifyError)
	}
}

func TestActionsVerifierThrottlesKeyFetch(test *testing.T) {
	fake := githubfake.New("id", "secret")
	defer fake.Close()
	now := time.Now()
	verifier := client.NewActionsVerifier(testAudience, fake.JWKSURL(), func() time.Time { return now })
	claims := githubfake.ActionsClaims{Audience: testAudience, RepositoryID: 1, Expires: now.Add(time.Minute)}
	for range 5 {
		_, _ = verifier.Verify(context.Background(), fake.SignTokenWithOtherKey(claims))
	}
	fetches := 0
	for _, call := range fake.Calls() {
		if call == "GET /jwks" {
			fetches++
		}
	}
	if fetches != 1 {
		test.Fatalf("公開鍵の取得は 1 回だけのはずです: %d 回", fetches)
	}
}
