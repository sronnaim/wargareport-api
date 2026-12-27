package citizen

import (
	"context"
	"errors"
	"uuid"

	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/model"
	"github.com/sronnaim/wargareport-api/internal/repo"
	"github.com/sronnaim/wargareport-api/internal/service"
	"github.com/sronnaim/wargareport-api/pkg/a2id"
)

type Service struct {
	ctzRepo repo.Citizen
}

func NewService(ctzRepo repo.Citizen) service.Citizen {
	return Service{
		ctzRepo: ctzRepo,
	}
}

func (s Service) RegisterCitizen(ctx context.Context, a2id *a2id.HashConfig, b dto.CreateCitizenBody) error {
	c, err := s.ctzRepo.FindByEmail(ctx, b.Email)
	if err != nil && !errors.Is(err, apierror.ErrCitizenNotFound) {
		return err
	}

	if uuid.Nil() != c.ID {
		return apierror.ErrDuplicateEmail
	}

	c, err = s.ctzRepo.FindByPhone(ctx, b.Phone)
	if err != nil && !errors.Is(err, apierror.ErrCitizenNotFound) {
		return err
	}

	if uuid.Nil() != c.ID {
		return apierror.ErrDuplicatePhone
	}

	if b.NIK != nil {
		c, err = s.ctzRepo.FindByNIK(ctx, *b.NIK)
		if err != nil && !errors.Is(err, apierror.ErrCitizenNotFound) {
			return err
		}

		if uuid.Nil() != c.ID {
			return apierror.ErrDuplicateNIK
		}
	}

	b.Pwd = a2id.GenHash(b.Pwd)
	err = s.ctzRepo.Create(ctx, b)
	if err != nil {
		return err
	}

	return nil
}

func (s Service) GetProfile(ctx context.Context, id string) (dto.Citizen, error) {
	c, err := s.ctzRepo.FindByID(ctx, id)

	if err != nil {
		return dto.Citizen{}, err
	}

	return toCitizenDTO(c), nil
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
