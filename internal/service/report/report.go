package report

import (
	"context"

	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/service"
)

type Service struct {
	txm service.TrxManager
}

func NewService(txm service.TrxManager) service.Report {
	return Service{
		txm: txm,
	}
}

func (s Service) Create(ctx context.Context, rf dto.CreateReportForm) (nr dto.Report, err error) {
	if err = s.txm.WithinTransaction(ctx, func(repos service.ServiceRepos) error {
		return nil
	}); err != nil {
		return
	}
	return
}
