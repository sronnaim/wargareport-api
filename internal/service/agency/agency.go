package agency

import (
	"context"
	"errors"

	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/model"
	"github.com/sronnaim/wargareport-api/internal/repo"
	"github.com/sronnaim/wargareport-api/internal/service"
)

type Service struct {
	agcRepo repo.Agency
}

func NewService(agcRepo repo.Agency) service.Agency {
	return Service{
		agcRepo: agcRepo,
	}
}

func (s Service) CreateAgency(ctx context.Context, b dto.CreateAgencyBody) error {
	a, err := s.agcRepo.FindByName(ctx, b.Name)
	if err != nil && !errors.Is(err, apierror.ErrAgencyNotFound) {
		return apierror.ErrInternalError
	}

	if a.Email != "" {
		return apierror.ErrDuplicateAgencyName
	}

	_, err = s.agcRepo.FindByEmail(ctx, b.Email)
	if err != nil && !errors.Is(err, apierror.ErrAgencyNotFound) {
		return apierror.ErrInternalError
	}

	if a.Email != "" {
		return apierror.ErrDuplicateEmail
	}

	err = s.agcRepo.Create(ctx, b)
	if err != nil {
		return apierror.ErrInternalError
	}

	return nil
}

func (s Service) GetAgencyByID(ctx context.Context, id string) (agc dto.Agency, err error) {
	magc, err := s.agcRepo.FindByID(ctx, id)

	if err != nil {
		return
	}

	return toAgencyDTO(magc), err
}

func (s Service) GetAgencies(ctx context.Context, q dto.FindAgenciesQuery) ([]dto.Agency, error) {
	as, err := s.agcRepo.FindAgencies(ctx, q)

	if err != nil {
		return nil, err
	}

	agencies := make([]dto.Agency, 0, len(as))

	for _, a := range as {
		agencies = append(agencies, toAgencyDTO(a))
	}

	return agencies, nil
}

func (s Service) UpdateAgency(ctx context.Context, id string, ub dto.UpdateAgencyBody) error {
	if ub.Name != nil {
		a, err := s.agcRepo.FindByName(ctx, *ub.Name)

		if err != nil && !errors.Is(err, apierror.ErrAgencyNotFound) {
			return apierror.ErrInternalError
		}

		if a.Email != "" {
			return apierror.ErrDuplicateAgencyName
		}
	}

	if ub.Email != nil {
		a, err := s.agcRepo.FindByEmail(ctx, *ub.Email)

		if err != nil && !errors.Is(err, apierror.ErrAgencyNotFound) {
			return apierror.ErrInternalError
		}

		if a.Email != "" {
			return apierror.ErrDuplicateEmail
		}
	}

	if err := s.agcRepo.UpdateAgency(ctx, id, ub); err != nil {
		return err
	}

	return nil
}

func toAgencyDTO(magc model.Agency) dto.Agency {
	return dto.Agency{
		ID:             magc.ID.String(),
		Name:           magc.Name,
		Jurisdiction:   magc.Jurisdiction,
		Phone:          magc.Phone,
		Email:          magc.Email,
		Address:        magc.Address,
		AvgResponseDay: magc.AvgResponseDay,
		CreatedAt:      magc.CreatedAt,
		UpdatedAt:      magc.UpdatedAt,
	}
}
