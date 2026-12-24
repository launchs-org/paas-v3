package model

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"unicode/utf8"
)

// defaultPasswordLength は、自動で作る password の、既定の文字数。
const defaultPasswordLength = 24

// passwordAlphabet は、自動で作る password に使う文字(英数字。記号は、設定ファイルやシェルで扱いにくいので入れない)。
const passwordAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

// GeneratePassword は、暗号論的な乱数で英数字の password を作る(余りで選ぶと偏るので、rand.Int で選ぶ)。
func GeneratePassword(length int) (string, error) {
	if length < 1 {
		return "", fmt.Errorf("password の長さは、1 以上です")
	}
	limit := big.NewInt(int64(len(passwordAlphabet)))
	characters := make([]byte, length)
	for index := range characters {
		choice, randomError := rand.Int(rand.Reader, limit)
		if randomError != nil {
			return "", fmt.Errorf("乱数を得られません: %w", randomError)
		}
		characters[index] = passwordAlphabet[choice.Int64()]
	}
	return string(characters), nil
}

// RequiredVariable は、入力が必須か(既定値が無く、自動生成でもないか)を返す。
func (variable Variable) RequiredVariable() bool {
	if variable.Type == VariablePassword && variable.Generate {
		return false
	}
	return variable.Default == nil
}

// validateValue は、変数の値 1 つが、型と制約に合うかを確かめる。
func validateValue(variable Variable, value string) error {
	switch variable.Type {
	case VariableInteger:
		number, parseError := strconv.Atoi(value)
		if parseError != nil {
			return fmt.Errorf("整数で入力してください")
		}
		if variable.Min != nil && number < *variable.Min {
			return fmt.Errorf("%d 以上で入力してください", *variable.Min)
		}
		if variable.Max != nil && number > *variable.Max {
			return fmt.Errorf("%d 以下で入力してください", *variable.Max)
		}
	case VariableBoolean:
		if value != "true" && value != "false" {
			return fmt.Errorf("true か false で入力してください")
		}
	case VariableChoice:
		for _, option := range variable.Options {
			if option.Value == value {
				return nil
			}
		}
		return fmt.Errorf("選択肢にない値です")
	case VariableString, VariablePassword:
		return validateText(variable, value)
	default:
	}
	return nil
}

// validateText は、string と password の、文字数、形、改行を確かめる。
func validateText(variable Variable, value string) error {
	if !utf8.ValidString(value) {
		return fmt.Errorf("UTF-8 のテキストで入力してください")
	}
	length := utf8.RuneCountInString(value)
	if variable.MinLength != nil && length < *variable.MinLength {
		return fmt.Errorf("%d 文字以上で入力してください", *variable.MinLength)
	}
	if variable.MaxLength != nil && length > *variable.MaxLength {
		return fmt.Errorf("%d 文字以下で入力してください", *variable.MaxLength)
	}
	if variable.Pattern != "" {
		if matched, matchError := regexp.MatchString("^(?:"+variable.Pattern+")$", value); matchError != nil || !matched {
			return fmt.Errorf("形式が合いません")
		}
	}
	for _, character := range value {
		if character == '\n' || character == '\r' || character == 0 {
			return fmt.Errorf("改行は使えません")
		}
	}
	return nil
}

// ResolveValues は、入力した値に、既定値と自動生成の password を補い、全部の変数の値を検査して返す。
// テンプレートに無い変数名は(綴りの間違いの可能性が高いので)断る。空の文字列は、入力が無い扱い。
func (template Template) ResolveValues(input map[string]string) (map[string]string, error) {
	known := map[string]bool{}
	for _, variable := range template.Variables {
		known[variable.Name] = true
	}
	for name := range input {
		if !known[name] {
			return nil, fmt.Errorf("変数 %q は、このテンプレートにありません", name)
		}
	}
	resolved := map[string]string{}
	for _, variable := range template.Variables {
		value := input[variable.Name]
		switch {
		case value != "":
		case variable.Type == VariablePassword && variable.Generate:
			length := defaultPasswordLength
			if variable.Length != nil {
				length = *variable.Length
			}
			generated, generateError := GeneratePassword(length)
			if generateError != nil {
				return nil, generateError
			}
			value = generated
		case variable.Default != nil:
			value = *variable.Default
		default:
			return nil, fmt.Errorf("%s(%s)の入力が必要です", variable.Label, variable.Name)
		}
		if valueError := validateValue(variable, value); valueError != nil {
			return nil, fmt.Errorf("%s(%s): %v", variable.Label, variable.Name, valueError)
		}
		resolved[variable.Name] = value
	}
	return resolved, nil
}
