package repo

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type ReportRepo struct {
	db *pgxpool.Pool
}

func NewReportRepo(dbconn *pgxpool.Pool) ReportRepo {
	return ReportRepo{
		db: dbconn,
	}
}
