package repo

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type AccRepo struct {
	db *pgxpool.Pool
}

func NewAccRepo(dbconn *pgxpool.Pool) AccRepo {
	return AccRepo{
		db: dbconn,
	}
}
