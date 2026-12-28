package category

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
	catRepo repo.Category
}

func NewService(catRepo repo.Category) service.Category {
	return Service{
		catRepo: catRepo,
	}
}

func (s Service) Add(ctx context.Context, cb dto.CreateCategoryBody) error {
	a, err := s.catRepo.FindByName(ctx, cb.Name)
	if err != nil && !errors.Is(err, apierror.ErrCategoryNotFound) {
		return apierror.ErrInternalError
	}

	if a.ID != 0 {
		return apierror.ErrDuplicateCategoryName
	}

	a, err = s.catRepo.FindByLabel(ctx, cb.Label)
	if err != nil && !errors.Is(err, apierror.ErrCategoryNotFound) {
		return apierror.ErrInternalError
	}

	if a.ID != 0 {
		return apierror.ErrDuplicateCategoryLabel
	}

	if err = s.catRepo.Create(ctx, cb); err != nil {
		return err
	}

	return nil
}

func (s Service) GetMany(ctx context.Context, q dto.FindCategoryQuery) (cs []dto.Category, err error) {
	mcs, err := s.catRepo.FindMany(ctx, q)

	if err != nil {
		return
	}

	for _, c := range mcs {
		cs = append(cs, toCatDTO(c))
	}

	return
}

func toCatDTO(cm model.Category) dto.Category {
	var daid *string

	if cm.DefaultAgencyID != nil {
		*daid = cm.DefaultAgencyID.String()
	}

	return dto.Category{
		ID:              cm.ID,
		Name:            cm.Name,
		Label:           cm.Label,
		Description:     cm.Description,
		SLAHours:        cm.SLAHours,
		DefaultAgencyID: daid,
		Icon:            string(cm.Icon),
		DeactivatedAt:   cm.DeactivatedAt,
		CreatedAt:       cm.CreatedAt,
		UpdatedAt:       cm.UpdatedAt,
	}
}
