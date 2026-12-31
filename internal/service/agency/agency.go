package agency

import (
	"context"

	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/model"
	repo "github.com/sronnaim/wargareport-api/internal/repo/persist"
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
	if err := s.agcRepo.Create(ctx, b); err != nil {
		return err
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
	as, err := s.agcRepo.FindMany(ctx, q)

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
	if err := s.agcRepo.Update(ctx, id, ub); err != nil {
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
