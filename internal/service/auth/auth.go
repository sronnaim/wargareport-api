package auth

import (
	"context"
	"errors"
	"log"

	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	repo "github.com/sronnaim/wargareport-api/internal/repo/persist"
	"github.com/sronnaim/wargareport-api/internal/service"
	"github.com/sronnaim/wargareport-api/pkg/a2id"
	"github.com/sronnaim/wargareport-api/pkg/jwt"
)

type Service struct {
	ssnRepo repo.Session
	accRepo repo.Account
	ctzRepo repo.Citizen
	cfgHash *a2id.HashConfig
}

func NewService(ssnRepo repo.Session, accRepo repo.Account, ctzRepo repo.Citizen, cfgHash *a2id.HashConfig) service.Auth {
	return Service{
		ssnRepo: ssnRepo,
		accRepo: accRepo,
		cfgHash: cfgHash,
		ctzRepo: ctzRepo,
	}
}

func (s Service) Login(ctx context.Context, jwtm jwt.JWTManager, b dto.LoginBody) (jwt string, err error) {
	acc, err := s.accRepo.FindByEmail(ctx, b.Email)

	if err != nil {
		if errors.Is(err, apierror.ErrResourceNotFound) {
			err = apierror.ErrAccNotFound
		}

		return jwt, err
	}

	if err = s.cfgHash.ComparePwd(acc.PwdHash, b.Pwd); err != nil {
		if errors.Is(err, a2id.ErrMismatchedHash) {
			return "", apierror.ErrInvalidCred
		}

		log.Println()
		return "", apierror.ErrInternalError
	}

	jwt, err = jwtm.GenJWT(jwtm.NewClaims(acc.ID.String(), acc.Role))
	if err != nil {
		log.Println(err.Error())
		return "", apierror.ErrInternalError
	}

	if err = s.ssnRepo.Create(ctx, jwt, acc.ID); err != nil {
		return "", err
	}

	return jwt, nil
}

func (s Service) Logout(ctx context.Context, jwt string) error {
	if err := s.ssnRepo.Verify(ctx, jwt); err != nil {
		if errors.Is(err, apierror.ErrResourceNotFound) {
			return apierror.ErrUnauthenticated
		}
	}

	if err := s.ssnRepo.Revoke(ctx, jwt); err != nil {
		if errors.Is(err, apierror.ErrResourceNotFound) {
			return apierror.ErrUnauthenticated
		}

		return err
	}

	return nil
}

func (s Service) Verify(ctx context.Context, jwt string) error {
	if err := s.ssnRepo.Verify(ctx, jwt); err != nil {
		if errors.Is(err, apierror.ErrResourceNotFound) {
			return apierror.ErrUnauthenticated
		}

		return err
	}

	return nil
}

func (s Service) RegisterCitizen(ctx context.Context, a2id *a2id.HashConfig, b dto.CreateCitizenBody) error {
	b.Pwd = a2id.GenHash(b.Pwd)
	if err := s.ctzRepo.Create(ctx, b); err != nil {
		return err
	}

	return nil
}

func (s Service) UpdatePassword(ctx context.Context, id string, b dto.UpdatePasswordBody) error {
	acc, err := s.accRepo.FindByID(ctx, id)

	if err != nil {
		if errors.Is(err, apierror.ErrResourceNotFound) {
			return apierror.ErrAccNotFound
		}

		return err
	}
	if err := s.cfgHash.ComparePwd(acc.PwdHash, b.PwdOld); err != nil {
		if errors.Is(err, a2id.ErrMismatchedHash) {
			return apierror.ErrInvalidCred
		}

		log.Println(err)
		return apierror.ErrInternalError
	}

	newHash := s.cfgHash.GenHash(b.PwdNew)
	if err := s.accRepo.UpdatePassword(ctx, id, newHash); err != nil {
		if errors.Is(err, apierror.ErrResourceNotFound) {
			return apierror.ErrAccNotFound
		}

		return err
	}

	return nil
}
