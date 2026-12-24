package service

import (
	"errors"

	"github.com/launchs-org/paas-v3/src/quota/model"
)

// asExceeded は、エラーの連なりから上限のエラーを取り出す。
func asExceeded(err error, target **model.ExceededError) bool { return errors.As(err, target) }
