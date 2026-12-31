package officer

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/model"
	repo "github.com/sronnaim/wargareport-api/internal/repo/persist"
	"github.com/sronnaim/wargareport-api/internal/service"
	"github.com/sronnaim/wargareport-api/pkg/a2id"
)

type Service struct {
	ofcRepo repo.Officer
}

func NewService(ofcRepo repo.Officer) service.Officer {
	return Service{
		ofcRepo: ofcRepo,
	}
}

func (s Service) Register(ctx context.Context, ob dto.CreateOfficerBody, a2id *a2id.HashConfig) (dto.CreateOfficerRes, error) {
	pwd := genPwd(8, "luns")
	hashPwd := a2id.GenHash(pwd)

	needBID := ob.BadgeID == nil

	var (
		aid string
		err error
	)

	for range 5 {
		if needBID {
			bid := genBadgeNum()
			ob.BadgeID = &bid
		}

		aid, err = s.ofcRepo.Create(ctx, ob, hashPwd)

		if !needBID || !errors.Is(err, apierror.ErrDuplicateOfficerBadge) {
			break
		}
	}

	if err != nil {
		return dto.CreateOfficerRes{}, err
	}

	return dto.CreateOfficerRes{
		ID:        aid,
		Email:     ob.Email,
		Pwd:       pwd,
		FullName:  ob.FullName,
		Role:      string(model.RoleOfficer),
		AgencyID:  ob.AgencyID,
		BadgeID:   *ob.BadgeID,
		Level:     ob.Level,
		CreatedAt: time.Now(),
	}, nil
}

// credits to https://dev.to/hrrydgls/building-a-simple-password-generator-in-go-from-idea-to-release-4hkb
func genPwd(length int, options string) string {
	charset := ""
	if strings.Contains(options, "l") {
		charset += "abcdefghijklmnopqrstuvwxyz"
	}
	if strings.Contains(options, "u") {
		charset += "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	}
	if strings.Contains(options, "n") {
		charset += "0123456789"
	}
	if strings.Contains(options, "s") {
		charset += "!@#$%^&*()_+-=[]{}|;:,.<>?"
	}

	password := make([]byte, length)
	for i := range password {
		password[i] = charset[rand.Intn(len(charset))]
	}
	return string(password)
}

func genBadgeNum() string {
	return fmt.Sprintf("WR-OFF-%08d", rand.Int31n(100_000_000))
}
