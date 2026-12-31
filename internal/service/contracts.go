package service

import (
	"context"

	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/pkg/a2id"
	"github.com/sronnaim/wargareport-api/pkg/jwt"
)

type (
	Auth interface {
		Login(ctx context.Context, jwtm jwt.JWTManager, b dto.LoginBody) (string, error)
		Logout(ctx context.Context, jwt string) error
		Verify(ctx context.Context, jwt string) error
		RegisterCitizen(ctx context.Context, a2id *a2id.HashConfig, b dto.CreateCitizenBody) error
		UpdatePassword(ctx context.Context, id string, b dto.UpdatePasswordBody) error
	}

	Agency interface {
		CreateAgency(ctx context.Context, b dto.CreateAgencyBody) error
		GetAgencies(ctx context.Context, q dto.FindAgenciesQuery) ([]dto.Agency, error)
		GetAgencyByID(ctx context.Context, id string) (dto.Agency, error)
		UpdateAgency(ctx context.Context, id string, ub dto.UpdateAgencyBody) error
	}

	Category interface {
		Add(ctx context.Context, cb dto.CreateCategoryBody) error
		GetMany(ctx context.Context, q dto.FindCategoryQuery) (cs []dto.Category, err error)
		UpdateOne(ctx context.Context, id uint8, ub dto.UpdateCategoryBody) error
		GetOne(ctx context.Context, id uint8) (dto.Category, error)
	}

	Citizen interface {
		GetProfile(ctx context.Context, id string) (dto.Citizen, error)
		UpdateProfile(ctx context.Context, id string, ub dto.UpdateCitizenBody) (dto.Citizen, error)
		UpdateAvatar(ctx context.Context, id, filename string) (prevAva string, err error)
	}

	Officer interface {
		Register(ctx context.Context, ob dto.CreateOfficerBody, a2id *a2id.HashConfig) (dto.CreateOfficerRes, error)
	}

	Report interface {
		CreateNew(ctx context.Context, rf dto.CreateReportForm) (dto.Report, error)
	}
)
