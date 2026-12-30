package service

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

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
	fn func(pgx.Tx) error,
) error {
	tx, err := tm.pool.Begin(ctx)

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
