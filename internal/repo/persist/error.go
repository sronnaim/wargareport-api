package persistrepo

import (
	"errors"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sronnaim/wargareport-api/internal/apierror"
)

var constraints = map[string]error{
	"accounts_email_key": apierror.ErrDuplicateEmail,

	"citizens_nik_key":                  apierror.ErrDuplicateCitizenNIK,
	"citizens_phone_key":                apierror.ErrDuplicatePhone,
	"citizens_account_id_fkey":          apierror.ErrAccNotFound,
	"notif_preferences_citizen_id_fkey": apierror.ErrCitizenNotFound,

	"agencies_name_lower_key": apierror.ErrDuplicateAgencyName,
	"agencies_email_key":      apierror.ErrDuplicateEmail,

	"categories_default_agency_id_fkey": apierror.ErrAgencyNotFound,
	"categories_name_lower_key":         apierror.ErrDuplicateAgencyName,
	"categories_label_lower_key":        apierror.ErrDuplicateCategoryLabel,

	"officers_badge_id_key":   apierror.ErrDuplicateOfficerBadge,
	"officers_agency_id_fkey": apierror.ErrAgencyNotFound,

	"sessions_account_id_fkey": apierror.ErrAccNotFound,
}

func MapError(err error, logPrefix string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return apierror.ErrResourceNotFound
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		if mapped, ok := constraints[pgErr.ConstraintName]; ok {
			return mapped
		}
	}

	log.Println(fmt.Errorf("[ERROR] %s: %w", logPrefix, err))
	return apierror.ErrInternalError
}
