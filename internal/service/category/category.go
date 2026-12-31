package category

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/model"
	"github.com/sronnaim/wargareport-api/internal/repo/cache"
	repo "github.com/sronnaim/wargareport-api/internal/repo/persist"
	"github.com/sronnaim/wargareport-api/internal/service"
)

type Service struct {
	catRepo repo.Category
	cache   cache.Cache
}

func NewService(catRepo repo.Category, cache cache.Cache) service.Category {
	return Service{
		catRepo: catRepo,
		cache:   cache,
	}
}

func (s Service) Add(ctx context.Context, cb dto.CreateCategoryBody) error {
	if err := s.catRepo.Create(ctx, cb); err != nil {
		return err
	}

	keyAll := "wr:categories:list:all"
	if err := s.cache.Del(ctx, keyAll); err != nil {
		log.Printf("[CACHE][ERROR] set '%s': %v\n", keyAll, err)
	}

	return nil
}

func (s Service) GetMany(ctx context.Context, q dto.FindCategoryQuery) (cs []dto.Category, err error) {
	useCache := strings.TrimSpace(q.Query) == ""

	key := fmt.Sprintf("wr:categories:list:all")

	if useCache {
		var cached []dto.Category
		if ok, err := s.cache.Get(ctx, key, &cached); ok {
			return cached, nil
		} else if err != nil {
			log.Printf("[CACHE][ERROR] get '%s': %v\n", key, err)
		}
	}

	mcs, err := s.catRepo.FindMany(ctx, q)

	if err != nil {
		return
	}

	for _, c := range mcs {
		cs = append(cs, toCatDTO(c))
	}

	if useCache {
		// cache miss
		if err := s.cache.Set(ctx, key, cs, time.Hour*24); err != nil {
			log.Printf("[CACHE][ERROR] set '%s': %v\n", key, err)
		}
	}

	return
}

func (s Service) GetOne(ctx context.Context, id uint8) (dto.Category, error) {
	key := fmt.Sprintf("wr:categories:%d", id)

	var cached dto.Category
	if ok, err := s.cache.Get(ctx, key, &cached); ok {
		return cached, nil
	} else if err != nil {
		log.Printf("[CACHE][ERROR] get '%s': %v\n", key, err)
	}

	cat, err := s.catRepo.FindByID(ctx, id)

	if err != nil {
		if errors.Is(err, apierror.ErrResourceNotFound) {
			return dto.Category{}, apierror.ErrCategoryNotFound
		}

		return dto.Category{}, err
	}

	// cache miss
	if err := s.cache.Set(ctx, key, toCatDTO(cat), time.Hour*24); err != nil {
		log.Printf("[CACHE][ERROR] set '%s': %v\n", key, err)
	}

	return toCatDTO(cat), nil
}

func (s Service) UpdateOne(ctx context.Context, id uint8, ub dto.UpdateCategoryBody) error {
	if err := s.catRepo.Update(ctx, id, ub); err != nil {
		return err
	}

	// Deletes cache, filled by next query
	keySelf := fmt.Sprintf("wr:categories:%d", id)
	keyAll := "wr:categories:list:all"
	if err := s.cache.Del(ctx, keySelf, keyAll); err != nil {
		log.Printf("[CACHE][ERROR] set '%s', '%s': %v\n", keySelf, keyAll, err)
	}

	return nil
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
