package category

import (
	"context"
	"errors"
	"log"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/model"
	"github.com/sronnaim/wargareport-api/internal/repo"
)

type Repo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) repo.Category {
	return Repo{
		db: db,
	}
}

func (r Repo) Create(ctx context.Context, cb dto.CreateCategoryBody) error {
	sql := `
		INSERT INTO categories 
			(name, label, description, sla_hours, default_agency_id, icon)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	args := []any{cb.Name, cb.Label, cb.Description, cb.SLAHours, cb.DefaultAgencyID, cb.Icon}
	tag, err := r.db.Exec(ctx, sql, args...)

	if err != nil || tag.RowsAffected() == 0 {
		if tag.RowsAffected() == 0 {
			err = errors.New("insert category affected no rows")
		}

		log.Println(err)
		return apierror.ErrInternalError
	}

	return nil
}

func (r Repo) FindMany(ctx context.Context, q dto.FindCategoryQuery) ([]model.Category, error) {
	return nil, nil
}

func (r Repo) FindByID(ctx context.Context, id uint8) (model.Category, error) {
	sql := `
		SELECT 
			id, name, label, description, sla_hours, default_agency_id, icon, deactivated_at, created_at, updated_at
		FROM categories
		WHERE id = $1
	`

	var c model.Category
	row := r.db.QueryRow(ctx, sql, id)

	dest := []any{&c.ID, &c.Name, &c.Label, &c.Description, &c.SLAHours, &c.DefaultAgencyID, &c.Icon, &c.DeactivatedAt, &c.CreatedAt, &c.UpdatedAt}

	if err := row.Scan(dest...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Category{}, apierror.ErrCategoryNotFound
		}

		log.Println(err)
		return model.Category{}, apierror.ErrInternalError
	}

	return c, nil
}

func (r Repo) FindByName(ctx context.Context, name string) (model.Category, error) {
	sql := `
		SELECT 
			id, name, label, description, sla_hours, default_agency_id, icon, deactivated_at, created_at, updated_at
		FROM categories
		WHERE LOWER(name) = $1
	`

	var c model.Category
	row := r.db.QueryRow(ctx, sql, strings.ToLower(name))

	dest := []any{&c.ID, &c.Name, &c.Label, &c.Description, &c.SLAHours, &c.DefaultAgencyID, &c.Icon, &c.DeactivatedAt, &c.CreatedAt, &c.UpdatedAt}

	if err := row.Scan(dest...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Category{}, apierror.ErrCategoryNotFound
		}

		log.Println(err)
		return model.Category{}, apierror.ErrInternalError
	}

	return c, nil
}

func (r Repo) FindByLabel(ctx context.Context, label string) (model.Category, error) {
	sql := `
		SELECT 
			id, name, label, description, sla_hours, default_agency_id, icon, deactivated_at, created_at, updated_at
		FROM categories
		WHERE LOWER(label) = $1
	`

	var c model.Category
	row := r.db.QueryRow(ctx, sql, strings.ToLower(label))

	dest := []any{&c.ID, &c.Name, &c.Label, &c.Description, &c.SLAHours, &c.DefaultAgencyID, &c.Icon, &c.DeactivatedAt, &c.CreatedAt, &c.UpdatedAt}

	if err := row.Scan(dest...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Category{}, apierror.ErrCategoryNotFound
		}

		log.Println(err)
		return model.Category{}, apierror.ErrInternalError
	}

	return c, nil
}
