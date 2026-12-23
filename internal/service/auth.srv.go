package service

import (
	"context"
	"errors"
	"log"

	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/pkg/a2id"
	"github.com/sronnaim/wargareport-api/internal/pkg/jwt"
	"github.com/sronnaim/wargareport-api/internal/repo"
)

type AuthService struct {
	sr   repo.SessionRepo
	ar   repo.AccRepo
	cfgh *a2id.HashConfig
}

func NewAuthService(sr repo.SessionRepo, ar repo.AccRepo, cfgh *a2id.HashConfig) AuthService {
	return AuthService{
		sr:   sr,
		ar:   ar,
		cfgh: cfgh,
	}
}

func (as AuthService) Login(ctx context.Context, jm jwt.JWTManager, b dto.LoginBody) (jwt string, err error) {
	acc, err := as.ar.FindByEmail(ctx, b.Email)

	if err != nil {
		return jwt, err
	}

	if err = as.cfgh.ComparePwd(acc.PwdHash, b.Pwd); err != nil {
		if errors.Is(err, a2id.ErrMismatchedHash) {
			return "", apierror.ErrInvalidCred
		}

		log.Println()
		return "", apierror.ErrInternalError
	}

	jwt, err = jm.GenJWT(jm.NewClaims(acc.ID.String(), acc.Role))
	if err != nil {
		log.Println(err.Error())
		return "", apierror.ErrInternalError
	}

	if err = as.sr.Create(ctx, jwt, acc.ID); err != nil {
		return "", err
	}

	return jwt, nil
}

func (as AuthService) Logout(ctx context.Context, jwt string) error {
	if err := as.sr.Verify(ctx, jwt); err != nil {
		return err
	}

	return as.sr.Revoke(ctx, jwt)
}

func (as AuthService) Verify(ctx context.Context, jwt string) error {
	return as.sr.Verify(ctx, jwt)
}
