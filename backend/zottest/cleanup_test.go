//go:build zot

// Package zottest は、実物の zot に対して、掃除の削除と GC を確かめる(sh deploy/registry/verify.sh で動かす)。
package zottest

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/launchs-org/paas-v3/src/registry/client"
	"github.com/launchs-org/paas-v3/src/registry/model"
	"github.com/launchs-org/paas-v3/src/registry/service"
	"github.com/launchs-org/paas-v3/src/runtime"
)

const (
	repositoryName = "00000000-0000-7000-8000-000000000001/00000000-0000-7000-8000-000000000002"
	manifestType   = "application/vnd.oci.image.manifest.v1+json"
)

// zot は、テストから zot を呼ぶ道具。
type zot struct {
	test     *testing.T
	url      string
	registry *model.Registry
}

// token は、actions だけを許す token を作る。
func (server zot) token(actions ...string) string {
	token, tokenError := server.registry.Token("zottest", []model.Access{{Type: "repository", Name: repositoryName, Actions: actions}}, time.Minute)
	if tokenError != nil {
		server.test.Fatal(tokenError)
	}
	return token
}

// call は、zot を呼んで、状態と Location を返す。
func (server zot) call(method string, target string, token string, contentType string, body []byte) (int, string) {
	request, requestError := http.NewRequestWithContext(context.Background(), method, target, bytes.NewReader(body))
	if requestError != nil {
		server.test.Fatal(requestError)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Accept", manifestType)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	response, sendError := http.DefaultClient.Do(request)
	if sendError != nil {
		server.test.Fatal(sendError)
	}
	defer func() { _ = response.Body.Close() }()
	_, _ = io.Copy(io.Discard, response.Body)
	return response.StatusCode, response.Header.Get("Location")
}

// digestOf は、中身の digest。
func digestOf(content []byte) string {
	sum := sha256.Sum256(content)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// blob は、中身を置いて、記述子を返す。
func (server zot) blob(mediaType string, content []byte) map[string]any {
	token := server.token(model.ActionPull, model.ActionPush)
	status, location := server.call(http.MethodPost, server.url+"/v2/"+repositoryName+"/blobs/uploads/", token, "", nil)
	if status != http.StatusAccepted {
		server.test.Fatalf("upload を始められません: %d", status)
	}
	base, _ := url.Parse(server.url)
	target, parseError := base.Parse(location)
	if parseError != nil {
		server.test.Fatal(parseError)
	}
	query := target.Query()
	query.Set("digest", digestOf(content))
	target.RawQuery = query.Encode()
	if status, _ = server.call(http.MethodPut, target.String(), token, "application/octet-stream", content); status != http.StatusCreated {
		server.test.Fatalf("blob を置けません: %d", status)
	}
	return map[string]any{"mediaType": mediaType, "digest": digestOf(content), "size": len(content)}
}

// image は、shared の層と、固有の層を持つ image を tag で push して、manifest と固有の層の digest を返す。
func (server zot) image(tag string, own string) (string, string) {
	config := server.blob("application/vnd.oci.image.config.v1+json", []byte(`{"architecture":"amd64","os":"linux","rootfs":{"type":"layers","diff_ids":[]},"label":"`+own+`"}`))
	shared := server.blob("application/vnd.oci.image.layer.v1.tar", []byte("shared layer"))
	layer := server.blob("application/vnd.oci.image.layer.v1.tar", []byte("layer of "+own))
	manifest, _ := json.Marshal(map[string]any{"schemaVersion": 2, "mediaType": manifestType, "config": config, "layers": []any{shared, layer}})
	status, _ := server.call(http.MethodPut, server.url+"/v2/"+repositoryName+"/manifests/"+tag, server.token(model.ActionPull, model.ActionPush), manifestType, manifest)
	if status != http.StatusCreated {
		server.test.Fatalf("manifest を置けません: %d", status)
	}
	layerDigest, _ := layer["digest"].(string)
	return digestOf(manifest), layerDigest
}

// status は、manifests か blobs の、今の状態。
func (server zot) status(kind string, digest string) int {
	status, _ := server.call(http.MethodHead, server.url+"/v2/"+repositoryName+"/"+kind+"/"+digest, server.token(model.ActionPull), "", nil)
	return status
}

// world は、DB と runtime の代わり。used を runtime の版が指す。
type world struct {
	images []model.Image
	used   []string
}

func (fake *world) RecordPushed(context.Context, string) error        { return nil }
func (fake *world) Alive(context.Context) ([]model.Image, error)      { return fake.images, nil }
func (fake *world) MarkDeleted(context.Context, model.Image) error    { return nil }
func (fake *world) SpecImages(context.Context) ([]string, error)      { return nil, nil }
func (fake *world) PendingRequests(context.Context) ([][]byte, error) { return nil, nil }
func (fake *world) Repositories(context.Context) (model.Repositories, error) {
	return model.Repositories{}, nil
}
func (fake *world) VersionsOf(context.Context, string) ([]string, error) { return nil, nil }
func (fake *world) ActiveTenants(context.Context) ([]string, error)      { return nil, nil }
func (fake *world) ListTenants(context.Context) ([]runtime.Tenant, error) {
	return []runtime.Tenant{{ID: "t"}}, nil
}
func (fake *world) Open(sealed []byte) ([]byte, error) { return sealed, nil }
func (fake *world) ListWorkloads(context.Context, string) ([]runtime.Workload, error) {
	return []runtime.Workload{{ID: "w"}}, nil
}
func (fake *world) ListSpecs(context.Context, string) ([]runtime.Spec, error) {
	var specs []runtime.Spec
	for index, digest := range fake.used {
		specs = append(specs, runtime.Spec{Version: index + 1, Image: "localhost:30501/" + repositoryName + "@" + digest})
	}
	return specs, nil
}

// connect は、verify.sh が起動した zot につなぐ。
func connect(test *testing.T) zot {
	test.Helper()
	content, readError := os.ReadFile(os.Getenv("ZOT_KEY")) //nolint:gosec // verify.sh が作った一時の鍵を読むだけ
	if readError != nil {
		test.Fatal("ZOT_KEY がありません。sh deploy/registry/verify.sh で動かしてください")
	}
	block, _ := pem.Decode(content)
	parsed, parseError := x509.ParsePKCS8PrivateKey(block.Bytes)
	if parseError != nil {
		test.Fatal(parseError)
	}
	key, _ := parsed.(*ecdsa.PrivateKey)
	registry := model.New("push", "localhost:30501", "paas-registry", model.Keys{Token: key, Password: []byte("test")}, time.Now)
	return zot{test: test, url: os.Getenv("ZOT_URL"), registry: registry}
}

// TestCleanup_実物のzot は、使っているもの(tag の無くなったものを含む)が GC の後も残り、使っていないものの中身が回収されることを確かめる。
func TestCleanup_実物のzot(test *testing.T) {
	server := connect(test)
	// 同じ commit の tag で 2 回 push すると、古い方は tag が無くなる。
	usedUntagged, usedUntaggedLayer := server.image("commit-1", "used-untagged")
	usedTagged, usedTaggedLayer := server.image("commit-1", "used-tagged")
	// 使っていないもの: tag のあるものと、tag の無くなったもの。
	unusedUntagged, unusedUntaggedLayer := server.image("commit-2", "unused-untagged")
	unusedTagged, unusedTaggedLayer := server.image("commit-2", "unused-tagged")
	// PaaS の記録に無いもの(push した直後など)。
	unrecorded, unrecordedLayer := server.image("commit-3", "unrecorded")
	server.image("commit-3", "newer")

	// pull と push の token では消せない(利用者とビルドの job に渡るのは、この 2 つまで)。
	for _, actions := range [][]string{{model.ActionPull}, {model.ActionPull, model.ActionPush}} {
		status, _ := server.call(http.MethodDelete, server.url+"/v2/"+repositoryName+"/manifests/"+unusedTagged, server.token(actions...), "", nil)
		if status != http.StatusUnauthorized && status != http.StatusForbidden {
			test.Fatalf("%v の token で削除が %d になりました", actions, status)
		}
	}

	fake := &world{used: []string{usedUntagged, usedTagged}}
	for _, digest := range []string{usedUntagged, usedTagged, unusedUntagged, unusedTagged} {
		fake.images = append(fake.images, model.Image{Repository: repositoryName, Digest: digest, PushedAt: time.Unix(0, 0)})
	}
	cleanup := service.NewCleanupService(service.Parts{Store: fake, Runtime: fake, Registry: client.NewZot(server.url, server.registry), Box: fake,
		Retention: model.Retention{Keep: 1, Grace: time.Hour}, Interval: time.Hour}, time.Now)
	deleted, cleanError := cleanup.Clean(context.Background())
	if cleanError != nil || deleted != 2 {
		test.Fatalf("2 つ消すはずが %d、%v でした", deleted, cleanError)
	}

	// GC が中身を回収するまで待つ(保存先のファイルが消えることで確かめる)。
	blobFile := func(digest string) string {
		return filepath.Join(os.Getenv("ZOT_DATA"), repositoryName, "blobs", "sha256", digest[len("sha256:"):])
	}
	gone := func(digest string) bool { _, statError := os.Stat(blobFile(digest)); return os.IsNotExist(statError) }
	for deadline := time.Now().Add(2 * time.Minute); !gone(unusedTaggedLayer) || !gone(unusedUntaggedLayer); time.Sleep(time.Second) {
		if time.Now().After(deadline) {
			test.Fatal("消したイメージの層が GC されません")
		}
	}
	// GC がもう何回か回っても、残すものは残る。
	time.Sleep(20 * time.Second)
	checkKept(test, server, gone, map[string]string{"使っている(tag なし)": usedUntagged, "使っている": usedTagged, "記録に無い(tag なし)": unrecorded},
		map[string]string{"使っている(tag なし)の層": usedUntaggedLayer, "使っている層": usedTaggedLayer, "記録に無いものの層": unrecordedLayer, "共有の層": digestOf([]byte("shared layer"))})
	for name, digest := range map[string]string{"tag あり": unusedTagged, "tag なし": unusedUntagged} {
		if status := server.status("manifests", digest); status != http.StatusNotFound {
			test.Errorf("消した(%s)manifest が %d です", name, status)
		}
	}
	// もう無いものの削除は、成功とする。
	if deleteError := client.NewZot(server.url, server.registry).Delete(context.Background(), repositoryName, unusedTagged); deleteError != nil {
		test.Errorf("2 回目の削除: %v", deleteError)
	}
	if deleteError := client.NewZot(server.url, server.registry).Delete(context.Background(), "no/such-repository", unusedTagged); deleteError != nil {
		test.Errorf("無いリポジトリの削除: %v", deleteError)
	}
}

// checkKept は、残すはずの manifest と層が、残っていることを確かめる。
func checkKept(test *testing.T, server zot, gone func(string) bool, manifests map[string]string, layers map[string]string) {
	test.Helper()
	for name, digest := range manifests {
		if status := server.status("manifests", digest); status != http.StatusOK {
			test.Errorf("%s の manifest が %d です", name, status)
		}
	}
	for name, digest := range layers {
		if status := server.status("blobs", digest); status != http.StatusOK || gone(digest) {
			test.Errorf("%s が %d です", name, status)
		}
	}
}

// TestDelete_tagが2つ は、同じ manifest に tag が 2 つあるときの削除の結果を記録する(消えるか、エラーで残るかのどちらかであること)。
func TestDelete_tagが2つ(test *testing.T) {
	server := connect(test)
	digest, _ := server.image("first", "two-tags")
	server.image("second", "two-tags")
	deleteError := client.NewZot(server.url, server.registry).Delete(context.Background(), repositoryName, digest)
	status := server.status("manifests", digest)
	test.Logf("tag が 2 つの削除: error=%v、後の状態=%d", deleteError, status)
	if (deleteError == nil) != (status == http.StatusNotFound) {
		test.Errorf("削除の結果と状態が合いません: %v、%d", deleteError, status)
	}
}
