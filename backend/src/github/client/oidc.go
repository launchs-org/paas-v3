package client

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/launchs-org/paas-v3/src/github/model"
)

const (
	// ActionsIssuer は、GitHub Actions の OIDC token の発行者。
	ActionsIssuer = "https://token.actions.githubusercontent.com"
	// keyRefetchInterval は、公開鍵を取り直す間隔の下限(知らない kid を送りつけられても、取得を繰り返さない)。
	keyRefetchInterval = time.Minute
	// maxJWKSBytes は、公開鍵の一覧として読む大きさの上限。
	maxJWKSBytes = 256 * 1024
	// clockLeeway は、GitHub との時計のずれの許容。
	clockLeeway = time.Minute
)

// ErrInvalidActionsToken は、GitHub Actions の token として認められないとき。
var ErrInvalidActionsToken = errors.New("GitHub Actions の token が正しくありません")

// actionsTokenClaims は、token の中身。
type actionsTokenClaims struct {
	jwt.RegisteredClaims
	// RepositoryID は、文字列で入る。WorkflowRef は、実行した workflow。Ref は、実行したブランチ。
	RepositoryID string `json:"repository_id"`
	WorkflowRef  string `json:"workflow_ref"`
	Ref          string `json:"ref"`
}

// ActionsVerifier は、GitHub Actions の OIDC token を確かめる。公開鍵は、取得して覚えておく。
type ActionsVerifier struct {
	// audience は、token の宛先として認める値(この PaaS の公開 URL)。jwksURL は、公開鍵の取得先。
	audience string
	jwksURL  string
	// httpClient は、公開鍵の取得に使う。now は、現在の時刻(試験で差し替える)。
	httpClient *http.Client
	now        func() time.Time
	// mutex は、下の 2 つを守る。keys は、kid ごとの公開鍵。attemptedAt は、最後に取得を試みた時刻。
	mutex       sync.Mutex
	keys        map[string]*rsa.PublicKey
	attemptedAt time.Time
}

// NewActionsVerifier は、確認の道具を作る(ここでは取得しない)。jwksURL が空なら GitHub の公開鍵を使う。audience が空なら、すべての token を断る。
func NewActionsVerifier(audience string, jwksURL string, now func() time.Time) *ActionsVerifier {
	if jwksURL == "" {
		jwksURL = ActionsIssuer + "/.well-known/jwks"
	}
	return &ActionsVerifier{audience: audience, jwksURL: jwksURL, httpClient: &http.Client{Timeout: requestTimeout}, now: now, keys: map[string]*rsa.PublicKey{}}
}

// Verify は、token の署名、発行者、宛先、期限を確かめて、中身を返す。認められなければ ErrInvalidActionsToken を包んだエラー。
func (verifier *ActionsVerifier) Verify(ctx context.Context, token string) (model.ActionsClaims, error) {
	// 宛先が決まっていなければ、確かめられないので、全て断る。
	if verifier.audience == "" {
		return model.ActionsClaims{}, ErrInvalidActionsToken
	}
	// 署名の方式は RS256 だけを認め、発行者、宛先、期限を必須にする。
	var claims actionsTokenClaims
	parser := jwt.NewParser(jwt.WithValidMethods([]string{"RS256"}), jwt.WithIssuer(ActionsIssuer), jwt.WithAudience(verifier.audience),
		jwt.WithExpirationRequired(), jwt.WithTimeFunc(verifier.now), jwt.WithLeeway(clockLeeway))
	_, parseError := parser.ParseWithClaims(token, &claims, func(parsed *jwt.Token) (any, error) {
		keyID, _ := parsed.Header["kid"].(string)
		return verifier.key(ctx, keyID)
	})
	if parseError != nil {
		return model.ActionsClaims{}, fmt.Errorf("%w: %v", ErrInvalidActionsToken, parseError) //nolint:errorlint // jwt のエラーは文だけを残す(token の中身を含まない)
	}
	repositoryID, numberError := strconv.ParseInt(claims.RepositoryID, 10, 64)
	if numberError != nil || repositoryID <= 0 {
		return model.ActionsClaims{}, ErrInvalidActionsToken
	}
	return model.ActionsClaims{RepositoryID: repositoryID, WorkflowRef: claims.WorkflowRef, Ref: claims.Ref}, nil
}

// key は、kid の公開鍵を返す。覚えていなければ、間隔を空けて取り直す。
func (verifier *ActionsVerifier) key(ctx context.Context, keyID string) (*rsa.PublicKey, error) {
	// 取得も含めて、1 つずつ行う。
	verifier.mutex.Lock()
	defer verifier.mutex.Unlock()
	if key, found := verifier.keys[keyID]; found {
		return key, nil
	}
	if !verifier.attemptedAt.IsZero() && verifier.now().Sub(verifier.attemptedAt) < keyRefetchInterval {
		return nil, ErrInvalidActionsToken
	}
	verifier.attemptedAt = verifier.now()
	// 取得できなければ、覚えている鍵は変えない。
	fetched, fetchError := verifier.fetch(ctx)
	if fetchError != nil {
		return nil, fetchError
	}
	verifier.keys = fetched
	if key, found := verifier.keys[keyID]; found {
		return key, nil
	}
	return nil, ErrInvalidActionsToken
}

// fetch は、公開鍵の一覧を取得する。RSA の鍵だけを使う。
func (verifier *ActionsVerifier) fetch(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	request, requestError := http.NewRequestWithContext(ctx, http.MethodGet, verifier.jwksURL, nil)
	if requestError != nil {
		return nil, requestError
	}
	response, doError := verifier.httpClient.Do(request)
	if doError != nil {
		return nil, errors.New("公開鍵を取得できませんでした")
	}
	defer func() { _ = response.Body.Close() }() // 読み終わった後の失敗は、打つ手が無い
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("公開鍵の取得が %d を返しました", response.StatusCode)
	}
	var set struct {
		Keys []struct {
			KeyType  string `json:"kty"`
			KeyID    string `json:"kid"`
			Modulus  string `json:"n"`
			Exponent string `json:"e"`
		} `json:"keys"`
	}
	if decodeError := json.NewDecoder(io.LimitReader(response.Body, maxJWKSBytes)).Decode(&set); decodeError != nil {
		return nil, errors.New("公開鍵を解釈できませんでした")
	}
	keys := map[string]*rsa.PublicKey{}
	for _, item := range set.Keys {
		modulus, modulusError := base64.RawURLEncoding.DecodeString(item.Modulus)
		exponent, exponentError := base64.RawURLEncoding.DecodeString(item.Exponent)
		// 壊れた鍵は、飛ばす。
		if item.KeyType != "RSA" || item.KeyID == "" || modulusError != nil || exponentError != nil || len(modulus) == 0 || len(exponent) == 0 {
			continue
		}
		keys[item.KeyID] = &rsa.PublicKey{N: new(big.Int).SetBytes(modulus), E: int(new(big.Int).SetBytes(exponent).Int64())}
	}
	if len(keys) == 0 {
		return nil, errors.New("使える公開鍵がありません")
	}
	return keys, nil
}
