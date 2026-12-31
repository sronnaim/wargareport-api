package category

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

func NewRepo(db repo.DBTX) repo.Category {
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

	if err != nil {
		return repo.MapError(err, "repo/category.Create")
	}

	if tag.RowsAffected() == 0 {
		log.Println("[ERROR] repo/category.Create: insert into categories affected no rows")
		return apierror.ErrInternalError
	}

	return nil
}

func (r Repo) FindMany(ctx context.Context, q dto.FindCategoryQuery) ([]model.Category, error) {
	sql := `
		SELECT id,
			name,
			label,
			description,
			sla_hours,
			default_agency_id,
			icon,
			deactivated_at,
			created_at,
			updated_at
		FROM categories
		WHERE LOWER(name) LIKE '%' || $1 || '%'
		ORDER BY name ASC
	`

	args := []any{strings.ToLower(q.Query)}
	rows, err := r.db.Query(ctx, sql, args...)

	if err != nil {
		log.Println(fmt.Errorf("[ERROR] repo/category.FindMany: %w", err))
		return nil, apierror.ErrInternalError
	}

	cs := make([]model.Category, 0)

	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Label, &c.Description, &c.SLAHours, &c.DefaultAgencyID, &c.Icon, &c.DeactivatedAt, &c.CreatedAt, &c.UpdatedAt); err != nil {
			log.Println(fmt.Errorf("[ERROR] repo/category.FindMany: %w", err))
			return nil, apierror.ErrInternalError
		}

		cs = append(cs, c)
	}

	return cs, nil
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
		repo.MapError(err, "repo/category.FindByID")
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
		return c, repo.MapError(err, "repo/category.FindByName")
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
		return c, repo.MapError(err, "repo/category.FindByLabel")
	}

	return c, nil
}

func (r Repo) Update(ctx context.Context, id uint8, ub dto.UpdateCategoryBody) error {
	sql := `
		UPDATE categories
		SET name = COALESCE($2, name),
				label = COALESCE($3, label),
				description = COALESCE($4, description),
				sla_hours = COALESCE($5, sla_hours),
				default_agency_id = COALESCE($6, default_agency_id),
				icon = COALESCE($7, icon),
				updated_at = now()
		WHERE id = $1
	`

	args := []any{id, ub.Name, ub.Label, ub.Description, ub.SLAHours, ub.DefaultAgencyID, ub.Icon}
	tag, err := r.db.Exec(ctx, sql, args...)

	if err != nil {
		repo.MapError(err, "repo/category.Update")
	}

	if tag.RowsAffected() == 0 {
		return apierror.ErrCategoryNotFound
	}

	return nil
}
