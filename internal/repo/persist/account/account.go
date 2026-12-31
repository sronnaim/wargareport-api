package account

import (
	"context"
	"log"

	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/model"
	repo "github.com/sronnaim/wargareport-api/internal/repo/persist"
)

type Repo struct {
	db repo.DBTX
}

func NewRepo(db repo.DBTX) repo.Account {
	return Repo{
		db: db,
	}
}

func (r Repo) FindByEmail(ctx context.Context, email string) (model.Account, error) {
	sql := `
		SELECT id, email, password_hash, role, created_at FROM accounts WHERE email = $1
	`

	row := r.db.QueryRow(ctx, sql, email)

	var a model.Account
	if err := row.Scan(&a.ID, &a.Email, &a.PwdHash, &a.Role, &a.CreatedAt); err != nil {
		return a, repo.MapError(err, "repo/account.FindByEmail")
	}

	return a, nil
}

func (r Repo) FindByID(ctx context.Context, id string) (model.Account, error) {
	sql := `
		SELECT id, email, password_hash, role, created_at FROM accounts WHERE id = $1
	`

	row := r.db.QueryRow(ctx, sql, id)

	var a model.Account
	if err := row.Scan(&a.ID, &a.Email, &a.PwdHash, &a.Role, &a.CreatedAt); err != nil {
		return a, repo.MapError(err, "repo/account.FindByID")
	}

	return a, nil
}

func (r Repo) UpdatePassword(ctx context.Context, id string, newPwdHash string) error {
	sql := `
		UPDATE accounts
		SET password_hash = $2
		WHERE id = $1
	`
	tag, err := r.db.Exec(ctx, sql, id, newPwdHash)

	if err != nil {
		return repo.MapError(err, "repo/account.UpdatePassword")
	}

	if tag.RowsAffected() == 0 {
		log.Println("repo/account.UpdatePassword: update into account password_hash affected no rows")
		return apierror.ErrInternalError
	}

	return nil
}
