// Package service は、利用者に上限と使用量を見せる。
package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/quota/model"
)

// QuotaReader は、上限と使用量の読み出し(repository が満たす)。
type QuotaReader interface {
	Read(ctx context.Context, userID string) (model.Limits, model.Usage, error)
}

// QuotaService は、上限と使用量を返す。
type QuotaService struct {
	// reader は、読み出し口。
	reader QuotaReader
}

// NewQuotaService は、サービスを作る。
func NewQuotaService(reader QuotaReader) *QuotaService { return &QuotaService{reader: reader} }

// Get は、利用者の上限と使用量を返す。
func (svc *QuotaService) Get(ctx context.Context, userID string) (model.Limits, model.Usage, error) {
	limits, usage, readError := svc.reader.Read(ctx, userID)
	if readError != nil {
		return model.Limits{}, model.Usage{}, apperror.Internal(readError)
	}
	return limits, usage, nil
}

// ToConflict は、上限のエラー(ExceededError)を 409 にする。上限のエラーでなければ、そのまま返す。
func ToConflict(err error) error {
	var exceeded *model.ExceededError
	if asExceeded(err, &exceeded) {
		return apperror.Conflict("quota_exceeded", exceeded.Error())
	}
	return err
}
