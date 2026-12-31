package session

import (
	"context"
	"log"
	"uuid"

	"github.com/sronnaim/wargareport-api/internal/apierror"
	repo "github.com/sronnaim/wargareport-api/internal/repo/persist"
)

type Repo struct {
	db repo.DBTX
}

func NewRepo(dbconn repo.DBTX) repo.Session {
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
		return repo.MapError(err, "repo/session.Create")
	}

	if tag.RowsAffected() == 0 {
		log.Println("[ERROR] repo/session.Create: insert into session affected no rows")
		return apierror.ErrInternalError
	}

	return nil
}

func (r Repo) Verify(ctx context.Context, token string) error {
	sql := `
		SELECT token FROM sessions WHERE token = $1
	`

	if err := r.db.QueryRow(ctx, sql, token).Scan(nil); err != nil {
		return repo.MapError(err, "repo/session.Verify")
	}

	return nil
}

func (r Repo) Revoke(ctx context.Context, t string) error {
	sql := `
		DELETE FROM sessions WHERE token = $1		
	`
	tag, err := r.db.Exec(ctx, sql, t)

	if err != nil {
		return repo.MapError(err, "repo/session.Revoke")
	}

	if tag.RowsAffected() == 0 {
		return apierror.ErrResourceNotFound
	}

	return nil
}
