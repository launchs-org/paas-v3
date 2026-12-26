// Package model は、PaaS が持つレジストリの規則(リポジトリの名前、署名した token、pull のパスワード、認証情報を足す条件)を持つ。
package model

import (
	"crypto/ecdsa"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// userPrefix は、pull のユーザー名の頭(後ろはプロジェクトの ID)。
const userPrefix = "p-"

// ActionPull と ActionPush は、token が許す操作。
const (
	ActionPull = "pull"
	ActionPush = "push"
	// ActionDelete は、掃除だけが使う。利用者とビルドの job に渡る token には、決して入れない。
	ActionDelete = "delete"
)

// Access は、token が許すリポジトリと操作。
type Access struct {
	// Type は "repository"。Name は、リポジトリ。Actions は、操作。
	Type    string   `json:"type"`
	Name    string   `json:"name"`
	Actions []string `json:"actions"`
}

// Registry は、レジストリの名前と鍵。
type Registry struct {
	// PushHost と PullHost は、ビルドの job とノードから見た名前。
	PushHost string
	PullHost string
	// Service は、token の宛先(aud)。
	Service string
	// tokenKey は、署名の鍵。passwordKey は、pull のパスワードを作る鍵。どちらも秘密。
	tokenKey    *ecdsa.PrivateKey
	passwordKey []byte
	// clock は、今の時刻。
	clock func() time.Time
}

// Keys は、レジストリの鍵。
type Keys struct {
	// Token は、token に署名する鍵。Password は、pull のパスワードの元になる鍵。
	Token    *ecdsa.PrivateKey
	Password []byte
}

// New は、レジストリを作る。
func New(pushHost string, pullHost string, service string, keys Keys, clock func() time.Time) *Registry {
	return &Registry{PushHost: pushHost, PullHost: pullHost, Service: service, tokenKey: keys.Token, passwordKey: keys.Password, clock: clock}
}

// Repository は、プロジェクトのビルド 1 つの、リポジトリの名前。先頭をプロジェクトにして、権限をこの区切りで決める。
func Repository(projectID string, buildID string) string { return projectID + "/" + buildID }

// PullImage は、ノードが取るイメージの参照(digest の形)。
func (registry *Registry) PullImage(repository string, digest string) string {
	return registry.PullHost + "/" + repository + "@" + digest
}

// Password は、プロジェクトの pull のパスワード。鍵から作るので、保存しない。
func (registry *Registry) Password(projectID string) string {
	mac := hmac.New(sha256.New, registry.passwordKey)
	_, _ = mac.Write([]byte("registry-pull:" + projectID))
	return hex.EncodeToString(mac.Sum(nil))
}

// Attach は、イメージがこのレジストリの「送り先のプロジェクト」の下を指すときだけ、pull の認証情報を足す。
// 他のプロジェクトのイメージには足さないので、名前を知っていても取れない。nil のレジストリ(機能が無い)では何もしない。
func (registry *Registry) Attach(projectID string, spec *runtime.SpecInput) {
	if registry == nil || projectID == "" || !strings.HasPrefix(spec.Image, registry.PullHost+"/"+projectID+"/") {
		return
	}
	spec.ImagePullAuth = &runtime.ImagePullAuth{Username: userPrefix + projectID, Password: registry.Password(projectID)}
}

// Authenticate は、pull のユーザー名とパスワードを確かめて、プロジェクトの ID を返す。
func (registry *Registry) Authenticate(username string, password string) (string, bool) {
	projectID, found := strings.CutPrefix(username, userPrefix)
	if !found || projectID == "" || strings.Contains(projectID, "/") {
		return "", false
	}
	return projectID, subtle.ConstantTimeCompare([]byte(registry.Password(projectID)), []byte(password)) == 1
}

// PullAccess は、求められた範囲(repository:名前:操作)のうち、そのプロジェクトに許すもの(自分の下の pull だけ)を返す。
func PullAccess(projectID string, scopes []string) []Access {
	access := []Access{}
	for _, scope := range scopes {
		for _, one := range strings.Fields(scope) {
			parts := strings.Split(one, ":")
			if len(parts) != 3 || parts[0] != "repository" || !strings.HasPrefix(parts[1], projectID+"/") || strings.Contains(parts[1], "..") {
				continue
			}
			if slices.Contains(strings.Split(parts[2], ","), ActionPull) {
				access = append(access, Access{Type: "repository", Name: parts[1], Actions: []string{ActionPull}})
			}
		}
	}
	return access
}

// Token は、access だけを許す、期限 lifetime の JWT(ES256)を作る。戻り値は秘密。
func (registry *Registry) Token(subject string, access []Access, lifetime time.Duration) (string, error) {
	now := registry.clock()
	header, headerError := encode(map[string]string{"alg": "ES256", "typ": "JWT"})
	if headerError != nil {
		return "", headerError
	}
	claims, claimsError := encode(map[string]any{"iss": "launchs-paas", "sub": subject, "aud": registry.Service, "iat": now.Unix(), "nbf": now.Add(-time.Minute).Unix(),
		"exp": now.Add(lifetime).Unix(), "access": access})
	if claimsError != nil {
		return "", claimsError
	}
	digest := sha256.Sum256([]byte(header + "." + claims))
	first, second, signError := ecdsa.Sign(rand.Reader, registry.tokenKey, digest[:])
	if signError != nil {
		return "", fmt.Errorf("token に署名できません: %w", signError)
	}
	signature := make([]byte, 64)
	first.FillBytes(signature[:32])
	second.FillBytes(signature[32:])
	return header + "." + claims + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

// encode は、値を JSON にして、base64url にする。
func encode(value any) (string, error) {
	encoded, marshalError := json.Marshal(value)
	if marshalError != nil {
		return "", fmt.Errorf("token の中身を作れません: %w", marshalError)
	}
	return base64.RawURLEncoding.EncodeToString(encoded), nil
}
