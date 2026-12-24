package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// ErrNameTaken は、同じ名前のものがすでにあるとき(一意の制約に当たったとき)のエラー。
var ErrNameTaken = errors.New("同じ名前がすでにあります")

// translate は、一意の制約の違反を ErrNameTaken にし、他は包む。
func translate(execError error, message string) error {
	if errors.Is(execError, gorm.ErrDuplicatedKey) {
		return ErrNameTaken
	}
	return fmt.Errorf("%s: %w", message, execError)
}
