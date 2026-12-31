package agency

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/model"
	repo "github.com/sronnaim/wargareport-api/internal/repo/persist"
)

type Repo struct {
	db repo.DBTX
}

func NewRepo(db repo.DBTX) repo.Agency {
	return Repo{
		db: db,
	}
}

func (r Repo) Create(ctx context.Context, b dto.CreateAgencyBody) error {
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
	tag, err := r.db.Exec(ctx, sql, b.Name, b.Jurisdiction, b.Phone, strings.ToLower(b.Email), b.Address, b.AvgResponseDay)

	if err != nil {
		return repo.MapError(err, "repo/agency.Create")
	}

	if tag.RowsAffected() == 0 {
		log.Println("insert into agencies affected no rows")
		return apierror.ErrInternalError
	}

	return nil
}

func (r Repo) FindByID(ctx context.Context, id string) (model.Agency, error) {
	sql := `
		SELECT
			id,
			name,
			jurisdiction,
			phone,
			email,
			address,
			avg_response_day,
			created_at,
			updated_at
		FROM agencies
		WHERE
			id = $1
	`
	var a model.Agency
	row := r.db.QueryRow(ctx, sql, id)

	if err := row.Scan(&a.ID, &a.Name, &a.Jurisdiction, &a.Phone, &a.Email, &a.Address, &a.AvgResponseDay, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return a, repo.MapError(err, "repo/agency.FindByID")
	}

	return a, nil
}

func (r Repo) FindByName(ctx context.Context, name string) (model.Agency, error) {
	sql := `
		SELECT
			id,
			name,
			jurisdiction,
			phone,
			email,
			address,
			avg_response_day,
			created_at,
			updated_at
		FROM agencies
		WHERE
			LOWER(name) = $1
	`
	var a model.Agency
	row := r.db.QueryRow(ctx, sql, strings.ToLower(name))

	if err := row.Scan(&a.ID, &a.Name, &a.Jurisdiction, &a.Phone, &a.Email, &a.Address, &a.AvgResponseDay, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return a, repo.MapError(err, "repo/agency.FindByName")
	}

	return a, nil
}

func (r Repo) FindByEmail(ctx context.Context, email string) (model.Agency, error) {
	sql := `
		SELECT
			id,
			name,
			jurisdiction,
			phone,
			email,
			address,
			avg_response_day,
			created_at,
			updated_at
		FROM agencies
		WHERE
			email = $1
	`
	var a model.Agency
	row := r.db.QueryRow(ctx, sql, strings.ToLower(email))

	if err := row.Scan(&a.ID, &a.Name, &a.Jurisdiction, &a.Phone, &a.Email, &a.Address, &a.AvgResponseDay, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return a, repo.MapError(err, "repo/agency.FindByEmail")
	}

	return a, nil
}

func (r Repo) FindMany(ctx context.Context, q dto.FindAgenciesQuery) (agcd []model.Agency, err error) {
	sql := `
		SELECT id,
			name,
			jurisdiction,
			phone,
			email,
			address,
			avg_response_day,
			created_at,
			updated_at
		FROM agencies
		WHERE LOWER(name) LIKE '%'|| $1 || '%'
			OR LOWER(jurisdiction) LIKE '%'|| $1 || '%'
		ORDER BY name ASC
		LIMIT $2
		OFFSET $3
	`

	as := make([]model.Agency, 0, q.Limit)

	rows, _ := r.db.Query(ctx, sql, strings.ToLower(q.Query), q.Limit, q.Offset)

	for rows.Next() {
		var a model.Agency
		dest := []any{&a.ID, &a.Name, &a.Jurisdiction, &a.Phone, &a.Email, &a.Address, &a.AvgResponseDay, &a.CreatedAt, &a.UpdatedAt}
		if err := rows.Scan(dest...); err != nil {
			log.Println(fmt.Errorf("[ERROR] repo/agency.FindMany: %w", err))
			return as, apierror.ErrInternalError
		}

		as = append(as, a)
	}

	return as, nil
}

func (r Repo) Update(ctx context.Context, id string, ub dto.UpdateAgencyBody) error {
	sql := `
        UPDATE agencies
        SET name             = COALESCE($2, name),
            jurisdiction     = COALESCE($3, jurisdiction),
            phone            = COALESCE($4, phone),
            email            = COALESCE($5, email),
            address          = COALESCE($6, address),
            avg_response_day = COALESCE($7, avg_response_day),
            updated_at       = now()
        WHERE id = $1
    `
	if ub.Email != nil {
		*ub.Email = strings.ToLower(*ub.Email)
	}

	args := []any{id, ub.Name, ub.Jurisdiction, ub.Phone, ub.Email, ub.Address, ub.AvgResponseDay}
	tag, err := r.db.Exec(ctx, sql, args...)

	if err != nil {
		return repo.MapError(err, "repo/agency.Update")
	}

	if tag.RowsAffected() == 0 {
		return apierror.ErrAgencyNotFound
	}

	return nil
}
