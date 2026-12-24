package repo

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/model"
)

type AgencyRepo struct {
	db *pgxpool.Pool
}

func NewAgencyRepo(db *pgxpool.Pool) AgencyRepo {
	return AgencyRepo{
		db: db,
	}
}

func (agr AgencyRepo) Create(ctx context.Context, b dto.CreateAgencyBody) error {
	sql := `
		INSERT INTO
			agencies (
				name,
				jurisdiction,
				phone,
				email,
				address,
				avg_response_day
			)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	tag, err := agr.db.Exec(ctx, sql, &b.Name, &b.Jurisdiction, &b.Phone, &b.Email, &b.Address, &b.AvgResponseDay)

	if err != nil || tag.RowsAffected() == 0 {
		if err != nil {
			log.Println(err.Error())
		}

		return apierror.ErrInternalError
	}

	return nil
}

func (agr AgencyRepo) FindByID(ctx context.Context, id string) (model.Agency, error) {
	// sql = `
	// 	SELECT
	// 		id,
	// 		name,
	// 		jurisdiction,
	// 		phone,
	// 		email,
	// 		address,
	// 		avg_response_day,
	// 		created_at,
	// 		updated_at
	// 	FROM agencies
	// 	WHERE
	// 		id = $1
	// `
	return model.Agency{}, nil
}
