package officer

import (
	"context"
	"strings"

	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/model"
	repo "github.com/sronnaim/wargareport-api/internal/repo/persist"
)

type Repo struct {
	db repo.DBTX
}

func NewRepo(db repo.DBTX) repo.Officer {
	return Repo{
		db: db,
	}
}

func (r Repo) Create(ctx context.Context, ob dto.CreateOfficerBody, pwdHash string) (id string, err error) {
	sql := `
		WITH new_acc AS
			(INSERT INTO accounts (email, password_hash, role)
			VALUES ($1,
							$2,
							'officer') RETURNING id)
		INSERT INTO officers (account_id, full_name, phone, agency_id, badge_id, level)
		SELECT id,
					$3,
					$4,
					$5,
					$6,
					$7
		FROM new_acc
		RETURNING account_id
	`

	args := []any{strings.ToLower(ob.Email), pwdHash, ob.FullName, ob.Phone, ob.AgencyID, ob.BadgeID, ob.Level}
	row := r.db.QueryRow(ctx, sql, args...)

	if err := row.Scan(&id); err != nil {
		return id, repo.MapError(err, "repo/officer.Create")
	}

	return
}

func (r Repo) FindByBadgeID(ctx context.Context, bid string) (model.Officer, error) {
	sql := `
		SELECT a.id,
					a.email,
					a.password_hash,
					a.role,
					o.full_name,
					o.phone,
					o.agency_id,
					o.level,
					o.badge_id,
					o.deactivated_at,
					a.created_at
		FROM officers o
		JOIN accounts a ON a.id = o.account_id
		WHERE o.badge_id = $1
	`

	row := r.db.QueryRow(ctx, sql, bid)

	var o model.Officer
	dest := []any{&o.ID, &o.Email, &o.PwdHash, &o.Role, &o.FullName, &o.Phone, &o.AgencyID, &o.Level, &o.BadgeID, &o.DeactivatedAt, &o.CreatedAt}
	if err := row.Scan(dest...); err != nil {
		return o, repo.MapError(err, "repo/officer.FindByBadgeID")
	}

	return o, nil
}
