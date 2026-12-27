package account

import (
	"context"
	"errors"
	"log"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/model"
	"github.com/sronnaim/wargareport-api/internal/repo"
)

type Repo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) repo.Account {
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
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Account{}, apierror.ErrAccNotFound
		}

		log.Println(err.Error())
		return model.Account{}, apierror.ErrInternalError
	}

	return a, nil
}

func (r Repo) FindByID(ctx context.Context, id uuid.UUID) (model.Account, error) {
	sql := `
		SELECT id, email, password_hash, role, created_at FROM accounts WHERE email = $1
	`

	row := r.db.QueryRow(ctx, sql, id)

	var a model.Account
	if err := row.Scan(&a.ID, &a.Email, &a.PwdHash, &a.Role, &a.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Account{}, apierror.ErrAccNotFound
		}

		log.Println(err.Error())
		return model.Account{}, apierror.ErrInternalError
	}

	return a, nil
}
