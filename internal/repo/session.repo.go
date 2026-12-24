package repo

import (
	"context"
	"errors"
	"log"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/wargareport-api/internal/apierror"
)

type SessionRepo struct {
	db *pgxpool.Pool
}

func NewSessionRepo(dbconn *pgxpool.Pool) SessionRepo {
	return SessionRepo{
		db: dbconn,
	}
}

func (sr SessionRepo) Create(ctx context.Context, token string, accountID uuid.UUID) error {
	sql := `
		INSERT INTO sessions (token, account_id) VALUES ($1, $2)
	`

	tag, err := sr.db.Exec(ctx, sql, token, accountID)

	if err != nil || tag.RowsAffected() == 0 {
		if err != nil {
			log.Println(err.Error())
		}

		return apierror.ErrInternalError
	}

	return nil
}

func (sr SessionRepo) Verify(ctx context.Context, token string) error {
	sql := `
		SELECT token FROM sessions WHERE token = $1
	`

	if err := sr.db.QueryRow(ctx, sql, token).Scan(nil); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apierror.ErrUnauthenticated
		}

		log.Println(err.Error())
		return apierror.ErrInternalError
	}

	return nil
}

func (sr SessionRepo) Revoke(ctx context.Context, t string) error {
	sql := `
		DELETE FROM sessions WHERE token = $1		
	`

	_, err := sr.db.Exec(ctx, sql, t)

	if err != nil {
		log.Println(err.Error())
		return apierror.ErrInternalError
	}

	return nil
}
