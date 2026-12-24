package repo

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
)

type CitizenRepo struct {
	db *pgxpool.Pool
}

func NewCitizenRepo(dbconn *pgxpool.Pool) CitizenRepo {
	return CitizenRepo{
		db: dbconn,
	}
}

func (cr CitizenRepo) Create(ctx context.Context, b dto.CreateCitizenBody) error {
	sql := `
		WITH
			new_acc AS (
				INSERT INTO
					accounts (email, password_hash, role)
				VALUES ($1, $2, 'citizen') RETURNING id
			),
			new_citizen AS (
				INSERT INTO
					citizens (
						account_id,
						full_name,
						phone,
						nik
					)
				SELECT id, $3, $4, $5
				FROM new_acc RETURNING account_id
			)
		INSERT INTO
			notif_preferences (citizen_id)
		SELECT account_id
		FROM new_citizen
	`
	tag, err := cr.db.Exec(ctx, sql, b.Email, b.Pwd, b.FullName, b.Phone, b.NIK)

	if err != nil || tag.RowsAffected() == 0 {
		log.Println(err.Error())
		return apierror.ErrInternalError
	}

	return nil
}

func (cr CitizenRepo) FindByEmail(ctx context.Context, email string) (model.Citizen, error) {
	sql := `
		SELECT a.id, a.email, a.role, c.full_name, a.password_hash, c.phone, c.avatar, c.nik, a.created_at, c.updated_at, n.status_updates, n.urgent_alerts, n.weekly_digest
		FROM
			accounts a
			JOIN citizens c ON c.account_id = a.id
			JOIN notif_preferences n ON n.citizen_id = c.account_id
		WHERE
			a.email = $1
	`

	var c model.Citizen
	row := cr.db.QueryRow(ctx, sql, strings.ToLower(email))

	if err := row.Scan(&c.ID, &c.Email, &c.Role, &c.FullName, &c.PwdHash, &c.Phone, &c.Avatar, &c.NIK, &c.CreatedAt, &c.UpdatedAt, &c.PrefStatus, &c.PrefUrgent, &c.PrefWeekly); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c, apierror.ErrCitizenNotFound
		}

		log.Println(err.Error())
		return c, apierror.ErrInternalError
	}

	return c, nil
}

func (cr CitizenRepo) FindByID(ctx context.Context, id string) (model.Citizen, error) {
	sql := `
		SELECT a.id, a.email, a.role, c.full_name, a.password_hash, c.phone, c.avatar, c.nik, a.created_at, c.updated_at, n.status_updates, n.urgent_alerts, n.weekly_digest
		FROM
			accounts a
			JOIN citizens c ON c.account_id = a.id
			JOIN notif_preferences n ON n.citizen_id = c.account_id
		WHERE
			a.id = $1
	`

	var c model.Citizen
	row := cr.db.QueryRow(ctx, sql, id)

	if err := row.Scan(&c.ID, &c.Email, &c.Role, &c.FullName, &c.PwdHash, &c.Phone, &c.Avatar, &c.NIK, &c.CreatedAt, &c.UpdatedAt, &c.PrefStatus, &c.PrefUrgent, &c.PrefWeekly); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c, apierror.ErrCitizenNotFound
		}

		log.Println(err.Error())
		return c, apierror.ErrInternalError
	}

	return c, nil
}

func (cr CitizenRepo) FindByNIK(ctx context.Context, nik string) (model.Citizen, error) {
	sql := `
		SELECT a.id, a.email, a.role, c.full_name, a.password_hash, c.phone, c.avatar, c.nik, a.created_at, c.updated_at, n.status_updates, n.urgent_alerts, n.weekly_digest
		FROM
			accounts a
			JOIN citizens c ON c.account_id = a.id
			JOIN notif_preferences n ON n.citizen_id = c.account_id
		WHERE
			c.nik = $1
	`

	var c model.Citizen
	row := cr.db.QueryRow(ctx, sql, nik)

	if err := row.Scan(&c.ID, &c.Email, &c.Role, &c.FullName, &c.PwdHash, &c.Phone, &c.Avatar, &c.NIK, &c.CreatedAt, &c.UpdatedAt, &c.PrefStatus, &c.PrefUrgent, &c.PrefWeekly); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c, apierror.ErrCitizenNotFound
		}

		log.Println(err.Error())
		return c, apierror.ErrInternalError
	}

	return c, nil
}

func (cr CitizenRepo) FindByPhone(ctx context.Context, phone string) (model.Citizen, error) {
	sql := `
		SELECT a.id, a.email, a.role, c.full_name, a.password_hash, c.phone, c.avatar, c.nik, a.created_at, c.updated_at, n.status_updates, n.urgent_alerts, n.weekly_digest
		FROM
			accounts a
			JOIN citizens c ON c.account_id = a.id
			JOIN notif_preferences n ON n.citizen_id = c.account_id
		WHERE
			c.phone = $1
	`

	var c model.Citizen
	row := cr.db.QueryRow(ctx, sql, phone)

	if err := row.Scan(&c.ID, &c.Email, &c.Role, &c.FullName, &c.PwdHash, &c.Phone, &c.Avatar, &c.NIK, &c.CreatedAt, &c.UpdatedAt, &c.PrefStatus, &c.PrefUrgent, &c.PrefWeekly); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c, apierror.ErrCitizenNotFound
		}

		log.Println(err.Error())
		return c, apierror.ErrInternalError
	}

	return c, nil
}
