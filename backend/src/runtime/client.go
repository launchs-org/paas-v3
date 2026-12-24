package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// maxResponseBytes は、runtime の応答の上限(Spec の一覧が大きいことがあるので、余裕を持たせる)。
const maxResponseBytes = 32 << 20

// Detail は、runtime が返す、入力の誤りの項目ごとの理由。
type Detail struct {
	// Field は、項目の場所。
	Field string `json:"field"`
	// Message は、理由。
	Message string `json:"message"`
}

// Error は、runtime が返したエラー。
type Error struct {
	// Status は、HTTP の状態。
	Status int
	// Code は、runtime の変わらない code(name_taken、quota_exceeded など)。
	Code string
	// Message は、runtime の説明。
	Message string
	// Details は、項目ごとの理由。
	Details []Detail
}

// Error は、error インターフェースの実装。
func (runtimeError *Error) Error() string {
	return fmt.Sprintf("runtime が %d(%s)を返しました: %s", runtimeError.Status, runtimeError.Code, runtimeError.Message)
}

// IsStatus は、エラーが指定の HTTP の状態の runtime のエラーかを返す。
func IsStatus(err error, status int) bool {
	var runtimeError *Error
	return errors.As(err, &runtimeError) && runtimeError.Status == status
}

// Client は、runtime の API を呼ぶ。
type Client struct {
	// baseURL は、runtime の URL(末尾の / なし)。
	baseURL string
	// apiKey は、PaaS の鍵(秘密)。ログとエラーの文には出さない。
	apiKey string
	// http は、通信の道具。
	http *http.Client
}

// NewClient は、クライアントを作る。
func NewClient(baseURL string, apiKey string) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, http: &http.Client{Timeout: 60 * time.Second}}
}

// newRequest は、鍵を付けた要求を作る。
func (client *Client) newRequest(ctx context.Context, method string, target string, body any) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		encoded, encodeError := json.Marshal(body)
		if encodeError != nil {
			return nil, fmt.Errorf("要求を組み立てられません: %w", encodeError)
		}
		reader = bytes.NewReader(encoded)
	}
	request, requestError := http.NewRequestWithContext(ctx, method, client.baseURL+target, reader)
	if requestError != nil {
		return nil, fmt.Errorf("要求を作れません: %w", requestError)
	}
	request.Header.Set("Authorization", "Bearer "+client.apiKey)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	return request, nil
}

// withQuery は、パスに問い合わせの値を付ける。
func withQuery(path string, query url.Values) string {
	if len(query) == 0 {
		return path
	}
	return path + "?" + query.Encode()
}

// do は、要求を送り、成功なら本文を destination に読む。失敗は *Error にする。
func (client *Client) do(ctx context.Context, method string, target string, body any, destination any) error {
	request, requestError := client.newRequest(ctx, method, target, body)
	if requestError != nil {
		return requestError
	}
	response, sendError := client.http.Do(request)
	if sendError != nil {
		return fmt.Errorf("runtime に問い合わせられません: %w", sendError)
	}
	defer closeBody(response.Body)
	payload, readError := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if readError != nil {
		return fmt.Errorf("runtime の応答を読めません: %w", readError)
	}
	if response.StatusCode >= http.StatusBadRequest {
		return parseError(response.StatusCode, payload)
	}
	if destination == nil || len(payload) == 0 {
		return nil
	}
	if decodeError := json.Unmarshal(payload, destination); decodeError != nil {
		return fmt.Errorf("runtime の応答を読めません: %w", decodeError)
	}
	return nil
}

// parseError は、エラーの応答を *Error にする。形が違えば、code を空にして状態だけ持つ。
func parseError(status int, payload []byte) error {
	var envelope struct {
		Error struct {
			Code    string   `json:"code"`
			Message string   `json:"message"`
			Details []Detail `json:"details"`
		} `json:"error"`
	}
	if json.Unmarshal(payload, &envelope) != nil {
		return &Error{Status: status, Message: "応答の形が正しくありません"}
	}
	return &Error{Status: status, Code: envelope.Error.Code, Message: envelope.Error.Message, Details: envelope.Error.Details}
}

// page は、一覧の応答 1 ページ。
type page[Item any] struct {
	// Items は、このページの分。
	Items []Item `json:"items"`
	// NextCursor は、次のページを取る値(最後なら nil)。
	NextCursor *string `json:"next_cursor"`
}

// listAll は、cursor をたどって、一覧をすべて読む。
func listAll[Item any](ctx context.Context, client *Client, path string, query url.Values) ([]Item, error) {
	var all []Item
	params := url.Values{}
	for key, values := range query {
		params[key] = values
	}
	params.Set("limit", strconv.Itoa(500))
	for {
		var current page[Item]
		if getError := client.do(ctx, http.MethodGet, withQuery(path, params), nil, &current); getError != nil {
			return nil, getError
		}
		all = append(all, current.Items...)
		if current.NextCursor == nil || *current.NextCursor == "" {
			return all, nil
		}
		params.Set("cursor", *current.NextCursor)
	}
}

// closeBody は、応答の本文を閉じる。閉じる失敗は、読み終わった後なので、打つ手が無い。
func closeBody(body io.Closer) {
	_ = body.Close() // 読み終わった後の失敗は、打つ手が無い
}
