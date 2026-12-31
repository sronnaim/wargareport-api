package persistrepo

import (
	"context"
	"uuid"

	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/model"
)

type (
	Account interface {
		FindByEmail(ctx context.Context, email string) (model.Account, error)
		FindByID(ctx context.Context, id string) (model.Account, error)
		UpdatePassword(ctx context.Context, id string, newPwdHash string) error
	}

	Agency interface {
		Create(ctx context.Context, b dto.CreateAgencyBody) error
		FindByID(ctx context.Context, id string) (model.Agency, error)
		FindByName(ctx context.Context, name string) (model.Agency, error)
		FindByEmail(ctx context.Context, email string) (model.Agency, error)
		FindMany(ctx context.Context, q dto.FindAgenciesQuery) ([]model.Agency, error)
		Update(ctx context.Context, id string, ub dto.UpdateAgencyBody) error
	}

	Category interface {
		Create(ctx context.Context, cb dto.CreateCategoryBody) error
		FindMany(ctx context.Context, q dto.FindCategoryQuery) ([]model.Category, error)
		FindByID(ctx context.Context, id uint8) (model.Category, error)
		FindByName(ctx context.Context, name string) (model.Category, error)
		FindByLabel(ctx context.Context, label string) (model.Category, error)
		Update(ctx context.Context, id uint8, ub dto.UpdateCategoryBody) error
	}

	Citizen interface {
		Create(ctx context.Context, b dto.CreateCitizenBody) error
		FindByEmail(ctx context.Context, email string) (model.Citizen, error)
		FindByID(ctx context.Context, id string) (model.Citizen, error)
		FindByNIK(ctx context.Context, nik string) (model.Citizen, error)
		FindByPhone(ctx context.Context, phone string) (model.Citizen, error)
		UpdateProfile(ctx context.Context, id string, ub dto.UpdateCitizenBody) (model.Citizen, error)
		UpdateAvatar(ctx context.Context, id, filename string) (prevAva string, err error)
	}

	Session interface {
		Create(ctx context.Context, token string, accountID uuid.UUID) error
		Verify(ctx context.Context, token string) error
		Revoke(ctx context.Context, t string) error
	}

	Officer interface {
		Create(ctx context.Context, ob dto.CreateOfficerBody, pwdHash string) (string, error)
		FindByBadgeID(ctx context.Context, bid string) (model.Officer, error)
	}

	Evidence interface {
		AddEvidences(ctx context.Context, rid string, es []dto.NewEvidence) error
	}

	Report interface {
		NewReport(ctx context.Context, rid, cid string, rb dto.CreateReportForm) error
	}
)
