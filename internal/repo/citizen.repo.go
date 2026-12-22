package repo

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/model"
)

type CitizenRepo struct {
	db *pgxpool.Pool
}

func NewCitizenRepo(dbconn *pgxpool.Pool) CitizenRepo {
	return CitizenRepo{
		db: dbconn,
	}
}

func (cr CitizenRepo) Create(ctx context.Context, b dto.CreateCitizenBody) (string, error) {
	sql := `
		WITH
			new_acc AS (
				INSERT INTO
					accounts (email, password_hash, role)
				VALUES ($1, $2, $3) RETURNING id
			),
			new_citizen AS (
				INSERT INTO
					citizens (
						account_id,
						fullname,
						phone,
						nik
					)
				SELECT id, $4, $5, $6
				FROM new_acc RETURNING account_id
			)
		INSERT INTO
			notif_preferences (citizen_id)
		SELECT account_id
		FROM new_citizen RETURNING citizen_id;
	`
	row := cr.db.QueryRow(ctx, sql, b.Email, b.Pwd, b.Role, b.FullName, b.Phone, b.NIK)

	var id string
	if err := row.Scan(&id); err != nil {
		log.Println(err.Error())
		return "", apierror.ErrInternalError
	}

	return id, nil
}

func (cr CitizenRepo) FindByEmail(ctx context.Context, email string) (model.Citizen, error) {

}
