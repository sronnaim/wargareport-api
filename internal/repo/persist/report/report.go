package report

import (
	"context"
	"log"

	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	repo "github.com/sronnaim/wargareport-api/internal/repo/persist"
)

type Repo struct {
	db repo.DBTX
}

func NewRepo(db repo.DBTX) repo.Report {
	return Repo{
		db: db,
	}
}

func (r Repo) NewReport(ctx context.Context, rid, cid string, rf dto.CreateReportForm) error {
	sql := `
		INSERT INTO reports (id, title, details, is_anon, disctrict_id, category_id, address, long, lat, full_name, email, status_id, email_alert, sms_alert, citizen_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`

	args := []any{rid, rf.Title, rf.Details, rf.IsAnon, rf.DistrictID, rf.CategoryID, rf.Address, rf.Long, rf.Lat, rf.FullName, rf.Email, rf.StatusID, rf.EmailAlert, rf.SMSAlert, cid}
	tag, err := r.db.Exec(ctx, sql, args...)

	if err != nil {
		return repo.MapError(err, "repo/report.NewReport")
	}

	if tag.RowsAffected() == 0 {
		log.Println("[ERROR] repo/report.NewReport: insert into reports affected no rows")
		return apierror.ErrInternalError
	}

	return nil
}
