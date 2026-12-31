package service

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	persistrepo "github.com/sronnaim/wargareport-api/internal/repo/persist"
	"github.com/sronnaim/wargareport-api/internal/repo/persist/account"
	"github.com/sronnaim/wargareport-api/internal/repo/persist/agency"
	"github.com/sronnaim/wargareport-api/internal/repo/persist/category"
	"github.com/sronnaim/wargareport-api/internal/repo/persist/citizen"
	"github.com/sronnaim/wargareport-api/internal/repo/persist/evidence"
	"github.com/sronnaim/wargareport-api/internal/repo/persist/officer"
	"github.com/sronnaim/wargareport-api/internal/repo/persist/report"
	"github.com/sronnaim/wargareport-api/internal/repo/persist/session"
)

type ServiceRepos struct {
	AccRepo persistrepo.Account
	AgcRepo persistrepo.Agency
	CatRepo persistrepo.Category
	CtzRepo persistrepo.Citizen
	EvdRepo persistrepo.Evidence
	OfcRepo persistrepo.Officer
	RptRepo persistrepo.Report
	SsnRepo persistrepo.Session
}

type TrxManager struct {
	pool *pgxpool.Pool
}

func NewTrxManager(pool *pgxpool.Pool) TrxManager {
	return TrxManager{
		pool: pool,
	}
}

func (tm TrxManager) WithinTransaction(
	ctx context.Context,
	fn func(ServiceRepos) error,
) error {
	tx, err := tm.pool.Begin(ctx)

	if err != nil {
		return err
	}

	rps := ServiceRepos{
		AccRepo: account.NewRepo(tx),
		AgcRepo: agency.NewRepo(tx),
		CatRepo: category.NewRepo(tx),
		CtzRepo: citizen.NewRepo(tx),
		EvdRepo: evidence.NewRepo(tx),
		OfcRepo: officer.NewRepo(tx),
		RptRepo: report.NewRepo(tx),
		SsnRepo: session.NewRepo(tx),
	}

	defer tx.Rollback(ctx)

	if err := fn(rps); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
