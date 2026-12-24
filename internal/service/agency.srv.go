package service

import (
	"context"
	"errors"

	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/repo"
)

type AgencyService struct {
	agr repo.AgencyRepo
}

func NewAgencyService(agr repo.AgencyRepo) AgencyService {
	return AgencyService{
		agr: agr,
	}
}

func (ags AgencyService) CreateAgency(ctx context.Context, b dto.CreateAgencyBody) error {
	a, err := ags.agr.FindBYName(ctx, b.Name)
	if err != nil && !errors.Is(err, apierror.ErrAgencyNotFound) {
		return apierror.ErrInternalError
	}

	if a.Email != "" {
		return apierror.ErrDuplicateAgencyName
	}

	_, err = ags.agr.FindByEmail(ctx, b.Email)
	if err != nil && !errors.Is(err, apierror.ErrAgencyNotFound) {
		return apierror.ErrInternalError
	}

	if a.Email != "" {
		return apierror.ErrDuplicateEmail
	}

	err = ags.agr.Create(ctx, b)
	if err != nil {
		return apierror.ErrInternalError
	}

	return nil
}
