package session

import (
	"context"
	"log"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/repo"
)

type Repo struct {
	db *pgxpool.Pool
}

func NewRepo(dbconn *pgxpool.Pool) repo.Session {
	return Repo{
		db: dbconn,
	}
}

func (r Repo) Create(ctx context.Context, token string, accountID uuid.UUID) error {
	sql := `
		INSERT INTO sessions (token, account_id) VALUES ($1, $2)
	`

	tag, err := r.db.Exec(ctx, sql, token, accountID)

	if err != nil {
		return repo.MapError(err)
	}

	if tag.RowsAffected() == 0 {
		log.Println("insert into session affected no rows")
		return apierror.ErrInternalError
	}

	return nil
}

func (r Repo) Verify(ctx context.Context, token string) error {
	sql := `
		SELECT token FROM sessions WHERE token = $1
	`

	if err := r.db.QueryRow(ctx, sql, token).Scan(nil); err != nil {
		return repo.MapError(err)
	}

	return nil
}

func (r Repo) Revoke(ctx context.Context, t string) error {
	sql := `
		DELETE FROM sessions WHERE token = $1		
	`
	tag, err := r.db.Exec(ctx, sql, t)

	if err != nil {
		return repo.MapError(err)
	}

	if tag.RowsAffected() == 0 {
		return apierror.ErrResourceNotFound
	}

	return nil
}
