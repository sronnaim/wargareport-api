package service

import (
	"context"
	"errors"
	"uuid"

	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/model"
	"github.com/sronnaim/wargareport-api/internal/pkg/a2id"
	"github.com/sronnaim/wargareport-api/internal/repo"
)

type CitizenService struct {
	cr repo.CitizenRepo
}

func NewCitizenService(cr repo.CitizenRepo) CitizenService {
	return CitizenService{
		cr: cr,
	}
}

func (cs CitizenService) RegisterCitizen(ctx context.Context, b dto.CreateCitizenBody) error {
	c, err := cs.cr.FindByEmail(ctx, b.Email)
	if err != nil && !errors.Is(err, apierror.ErrCitizenNotFound) {
		return err
	}

	if uuid.Nil() != c.ID {
		return apierror.ErrDuplicateEmail
	}

	c, err = cs.cr.FindByPhone(ctx, b.Phone)
	if err != nil && !errors.Is(err, apierror.ErrCitizenNotFound) {
		return err
	}

	if uuid.Nil() != c.ID {
		return apierror.ErrDuplicatePhone
	}

	if b.NIK != nil {
		c, err = cs.cr.FindByNIK(ctx, *b.NIK)
		if err != nil && !errors.Is(err, apierror.ErrCitizenNotFound) {
			return err
		}

		if uuid.Nil() != c.ID {
			return apierror.ErrDuplicateNIK
		}
	}

	b.Pwd = a2id.NewRecommendedHashConfig().GenHash(b.Pwd)
	err = cs.cr.Create(ctx, b)
	if err != nil {
		return err
	}

	return nil
}

func (cs CitizenService) GetProfile(ctx context.Context, id string) (dto.Citizen, error) {
	c, err := cs.cr.FindByID(ctx, id)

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
