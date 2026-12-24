//go:build apitest

package apitest

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// openAPIDocument は、docs/openapi.yaml を読んだもの。テストの中で、応答が文書のとおりかを確かめるために使う。
type openAPIDocument struct {
	paths   map[string]any
	schemas map[string]any
}

// loadDocument は、文書を読む。ハーネスが 1 度だけ呼んで持つ。
func loadDocument() (*openAPIDocument, error) {
	content, readError := os.ReadFile(filepath.Join("..", "docs", "openapi.yaml"))
	if readError != nil {
		return nil, readError
	}
	var root map[string]any
	if parseError := yaml.Unmarshal(content, &root); parseError != nil {
		return nil, parseError
	}
	components, _ := root["components"].(map[string]any)
	paths, _ := root["paths"].(map[string]any)
	schemas, _ := components["schemas"].(map[string]any)
	return &openAPIDocument{paths: paths, schemas: schemas}, nil
}

// resolve は、$ref をたどって、スキーマを返す。
func (doc *openAPIDocument) resolve(schema map[string]any) map[string]any {
	for {
		reference, ok := schema["$ref"].(string)
		if !ok {
			return schema
		}
		schema, _ = doc.schemas[strings.TrimPrefix(reference, "#/components/schemas/")].(map[string]any)
	}
}

// responseSchema は、メソッドとパスと状態に合う、応答のスキーマを探す(無ければ nil と、文書にその応答があるか)。
func (doc *openAPIDocument) responseSchema(method string, path string, status int) (map[string]any, bool, string) {
	for template, entry := range doc.paths {
		pattern := "^" + regexp.MustCompile(`\{[^/}]+\}`).ReplaceAllString(template, "[^/]+") + "$"
		if matched, _ := regexp.MatchString(pattern, path); !matched {
			continue
		}
		operation, _ := entry.(map[string]any)[strings.ToLower(method)].(map[string]any)
		if operation == nil {
			continue
		}
		responses, _ := operation["responses"].(map[string]any)
		response, found := responses[fmt.Sprint(status)].(map[string]any)
		if !found {
			return nil, false, template
		}
		content, _ := response["content"].(map[string]any)
		media, _ := content["application/json"].(map[string]any)
		schema, _ := media["schema"].(map[string]any)
		return schema, true, template
	}
	return nil, false, ""
}

// check は、値がスキーマに合うかを確かめて、食い違いの説明を返す。
func (doc *openAPIDocument) check(schema map[string]any, value any, where string) []string {
	schema = doc.resolve(schema)
	if schema == nil {
		return nil
	}
	if value == nil {
		if nullable, _ := schema["nullable"].(bool); nullable {
			return nil
		}
		return []string{where + ": null は、文書で nullable になっていません"}
	}
	if allowed, ok := schema["enum"].([]any); ok && !contains(allowed, value) {
		return []string{fmt.Sprintf("%s: 値 %v が enum にありません", where, value)}
	}
	switch schema["type"] {
	case "object":
		return doc.checkObject(schema, value, where)
	case "array":
		list, ok := value.([]any)
		if !ok {
			return []string{where + ": 配列ではありません"}
		}
		var problems []string
		itemSchema, _ := schema["items"].(map[string]any)
		for index, item := range list {
			problems = append(problems, doc.check(itemSchema, item, fmt.Sprintf("%s[%d]", where, index))...)
		}
		return problems
	}
	return checkScalar(schema, value, where)
}

// checkScalar は、文字列、数、真偽の型を確かめる。
func checkScalar(schema map[string]any, value any, where string) []string {
	valid := true
	switch schema["type"] {
	case "string":
		_, valid = value.(string)
	case "integer":
		number, ok := value.(float64)
		valid = ok && number == math.Trunc(number)
	case "number":
		_, valid = value.(float64)
	case "boolean":
		_, valid = value.(bool)
	}
	if !valid {
		return []string{fmt.Sprintf("%s: 型が %v ではありません", where, schema["type"])}
	}
	return nil
}

// checkObject は、オブジェクトの、必須の項目、知らない項目、中身を確かめる。
func (doc *openAPIDocument) checkObject(schema map[string]any, value any, where string) []string {
	object, ok := value.(map[string]any)
	if !ok {
		return []string{where + ": オブジェクトではありません"}
	}
	var problems []string
	properties, _ := schema["properties"].(map[string]any)
	required, _ := schema["required"].([]any)
	for _, name := range required {
		if _, present := object[name.(string)]; !present {
			problems = append(problems, fmt.Sprintf("%s: 必須の %s がありません", where, name))
		}
	}
	for key, item := range object {
		if property, known := properties[key].(map[string]any); known {
			problems = append(problems, doc.check(property, item, where+"."+key)...)
			continue
		}
		if extra, isSchema := schema["additionalProperties"].(map[string]any); isSchema {
			problems = append(problems, doc.check(extra, item, where+"."+key)...)
			continue
		}
		problems = append(problems, fmt.Sprintf("%s: 文書に無い項目 %s があります", where, key))
	}
	return problems
}

// contains は、列挙の中に値があるか。
func contains(allowed []any, value any) bool {
	for _, item := range allowed {
		if item == value {
			return true
		}
	}
	return false
}

// verifyResponse は、応答が文書どおりかを確かめ、食い違いを返す。
func (doc *openAPIDocument) verifyResponse(method string, path string, status int, payload []byte) []string {
	bare := strings.SplitN(path, "?", 2)[0]
	if !strings.HasPrefix(bare, "/api/v1/") {
		return nil
	}
	schema, documented, template := doc.responseSchema(method, bare, status)
	if template == "" {
		return []string{fmt.Sprintf("%s %s は、文書にありません", method, bare)}
	}
	if !documented {
		return []string{fmt.Sprintf("%s %s: 状態 %d は、文書にありません", method, template, status)}
	}
	if schema == nil || len(payload) == 0 {
		return nil
	}
	var value any
	if parseError := json.Unmarshal(payload, &value); parseError != nil {
		return []string{fmt.Sprintf("%s %s: JSON ではありません", method, template)}
	}
	problems := doc.check(schema, value, method+" "+template+" "+fmt.Sprint(status))
	return problems
}
