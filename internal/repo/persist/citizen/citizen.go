package citizen

import (
	"context"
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

func NewRepo(dbconn repo.DBTX) repo.Citizen {
	return Repo{
		db: dbconn,
	}
}

func (r Repo) Create(ctx context.Context, b dto.CreateCitizenBody) error {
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
	tag, err := r.db.Exec(ctx, sql, strings.ToLower(b.Email), b.Pwd, b.FullName, b.Phone, b.NIK)

	if err != nil {
		return repo.MapError(err, "repo/citizen.Create")
	}

	if tag.RowsAffected() == 0 {
		log.Println("[ERROR] repo/citizen.Create: insert into citizens affected no rows")
		return apierror.ErrInternalError
	}

	return nil
}

func (r Repo) FindByEmail(ctx context.Context, email string) (model.Citizen, error) {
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
	row := r.db.QueryRow(ctx, sql, strings.ToLower(email))

	if err := row.Scan(&c.ID, &c.Email, &c.Role, &c.FullName, &c.PwdHash, &c.Phone, &c.Avatar, &c.NIK, &c.CreatedAt, &c.UpdatedAt, &c.PrefStatus, &c.PrefUrgent, &c.PrefWeekly); err != nil {
		return c, repo.MapError(err, "repo/citizen.FindByEmail")
	}

	return c, nil
}

func (r Repo) FindByID(ctx context.Context, id string) (model.Citizen, error) {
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
	row := r.db.QueryRow(ctx, sql, id)

	if err := row.Scan(&c.ID, &c.Email, &c.Role, &c.FullName, &c.PwdHash, &c.Phone, &c.Avatar, &c.NIK, &c.CreatedAt, &c.UpdatedAt, &c.PrefStatus, &c.PrefUrgent, &c.PrefWeekly); err != nil {
		return c, repo.MapError(err, "repo/citizen.FindByID")
	}

	return c, nil
}

func (r Repo) FindByNIK(ctx context.Context, nik string) (model.Citizen, error) {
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
	row := r.db.QueryRow(ctx, sql, nik)

	if err := row.Scan(&c.ID, &c.Email, &c.Role, &c.FullName, &c.PwdHash, &c.Phone, &c.Avatar, &c.NIK, &c.CreatedAt, &c.UpdatedAt, &c.PrefStatus, &c.PrefUrgent, &c.PrefWeekly); err != nil {
		return c, repo.MapError(err, "repo/citizen.FindByNIK")
	}

	return c, nil
}

func (r Repo) FindByPhone(ctx context.Context, phone string) (model.Citizen, error) {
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
	row := r.db.QueryRow(ctx, sql, phone)

	if err := row.Scan(&c.ID, &c.Email, &c.Role, &c.FullName, &c.PwdHash, &c.Phone, &c.Avatar, &c.NIK, &c.CreatedAt, &c.UpdatedAt, &c.PrefStatus, &c.PrefUrgent, &c.PrefWeekly); err != nil {
		return c, repo.MapError(err, "repo/citizen.FindByPhone")
	}

	return c, nil
}

func (r Repo) UpdateProfile(ctx context.Context, id string, ub dto.UpdateCitizenBody) (c model.Citizen, err error) {
	sql := `
		WITH updated_pref AS
			(UPDATE notif_preferences
			SET status_updates = COALESCE($5, status_updates),
					urgent_alerts = COALESCE($6, urgent_alerts),
					weekly_digest = COALESCE($7, weekly_digest)
			WHERE citizen_id = $1 RETURNING citizen_id,
																			status_updates,
																			urgent_alerts,
																			weekly_digest)
		UPDATE citizens c
		SET full_name = COALESCE($2, c.full_name),
				phone = COALESCE($3, c.phone),
				nik = COALESCE($4, c.nik),
				updated_at = NOW()
		FROM updated_pref up
		JOIN accounts a ON a.id = up.citizen_id
		WHERE up.citizen_id = c.account_id RETURNING a.id,
																								a.email,
																								a.role,
																								c.full_name,
																								c.phone,
																								c.avatar,
																								c.nik,
																								up.status_updates,
																								up.urgent_alerts,
																								up.weekly_digest,
																								a.created_at,
																								c.updated_at
	`
	args := []any{id, ub.FullName, ub.Phone, ub.NIK, ub.Status, ub.Urgent, ub.Weekly}
	row := r.db.QueryRow(ctx, sql, args...)

	dest := []any{&c.ID, &c.Email, &c.Role, &c.FullName, &c.Phone, &c.Avatar, &c.NIK, &c.PrefStatus, &c.PrefUrgent, &c.PrefWeekly, &c.CreatedAt, &c.UpdatedAt}
	if err := row.Scan(dest...); err != nil {
		return c, repo.MapError(err, "repo/citizen.UpdateProfile")
	}

	return c, nil
}

func (r Repo) UpdateAvatar(ctx context.Context, id, filename string) (prevAva string, err error) {
	sql := `
		UPDATE citizens
		SET avatar = $2, updated_at = NOW()
		WHERE account_id = $1
		RETURNING COALESCE(old.avatar, '')
	`

	row := r.db.QueryRow(ctx, sql, id, filename)

	if err = row.Scan(&prevAva); err != nil {
		return prevAva, repo.MapError(err, "repo/citizen.UpdateAvatar")
	}

	return
}
