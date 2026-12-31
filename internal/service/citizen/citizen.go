package citizen

import (
	"context"
	"errors"

	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/model"
	repo "github.com/sronnaim/wargareport-api/internal/repo/persist"
	"github.com/sronnaim/wargareport-api/internal/service"
)

type Service struct {
	ctzRepo repo.Citizen
}

func NewService(ctzRepo repo.Citizen) service.Citizen {
	return Service{
		ctzRepo: ctzRepo,
	}
}

func (s Service) GetProfile(ctx context.Context, id string) (dto.Citizen, error) {
	c, err := s.ctzRepo.FindByID(ctx, id)

	if err != nil {
		return dto.Citizen{}, err
	}

	return toCitizenDTO(c), nil
}

func (s Service) UpdateProfile(ctx context.Context, id string, ub dto.UpdateCitizenBody) (dto.Citizen, error) {
	mc, err := s.ctzRepo.UpdateProfile(ctx, id, ub)

	if err != nil {
		if errors.Is(err, apierror.ErrResourceNotFound) {
			return dto.Citizen{}, apierror.ErrCitizenNotFound
		}

		return dto.Citizen{}, err
	}

	return toCitizenDTO(mc), nil
}

func (s Service) UpdateAvatar(ctx context.Context, id, filename string) (prevAva string, err error) {
	prevAva, err = s.ctzRepo.UpdateAvatar(ctx, id, filename)

	if err != nil {
		if errors.Is(err, apierror.ErrResourceNotFound) {
			err = apierror.ErrCitizenNotFound
			return
		}
		return
	}

	return
}

func toCitizenDTO(mc model.Citizen) dto.Citizen {
	return dto.Citizen{
		ID:       mc.ID.String(),
		Email:    mc.Email,
		Role:     mc.Role,
		FullName: mc.FullName,
		Phone:    mc.Phone,
		Avatar:   mc.Avatar,
		NIK:      mc.NIK,
		NotifsPref: dto.NotifsPref{
			Status: mc.PrefStatus,
			Urgent: mc.PrefUrgent,
			Weekly: mc.PrefWeekly,
		},
		UpdatedAt: mc.UpdatedAt,
		CreatedAt: mc.CreatedAt,
	}
}
