package service

import (
	"context"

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

func (ags AgencyService) CreateAgency(ctx context.Context, b dto.CreateAgencyBody) (dto.Agency, error) {
	return dto.Agency{}, nil
}
