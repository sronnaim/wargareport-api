package app

import (
	"context"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/sronnaim/wargareport-api/internal/config"
	"github.com/sronnaim/wargareport-api/internal/repo/cache"
	accr "github.com/sronnaim/wargareport-api/internal/repo/persist/account"
	agcr "github.com/sronnaim/wargareport-api/internal/repo/persist/agency"
	catr "github.com/sronnaim/wargareport-api/internal/repo/persist/category"
	ctzr "github.com/sronnaim/wargareport-api/internal/repo/persist/citizen"
	ofcr "github.com/sronnaim/wargareport-api/internal/repo/persist/officer"
	ssnr "github.com/sronnaim/wargareport-api/internal/repo/persist/session"
	"github.com/sronnaim/wargareport-api/internal/router"
	"github.com/sronnaim/wargareport-api/internal/service"
	agcs "github.com/sronnaim/wargareport-api/internal/service/agency"
	auths "github.com/sronnaim/wargareport-api/internal/service/auth"
	cats "github.com/sronnaim/wargareport-api/internal/service/category"
	ctzs "github.com/sronnaim/wargareport-api/internal/service/citizen"
	ofcs "github.com/sronnaim/wargareport-api/internal/service/officer"
	rpts "github.com/sronnaim/wargareport-api/internal/service/report"
	"github.com/sronnaim/wargareport-api/pkg/a2id"
	"github.com/sronnaim/wargareport-api/pkg/jwt"
)

type services struct {
	agcSrv  service.Agency
	authSrv service.Auth
	ctzSrv  service.Citizen
	catSrv  service.Category
	ofcSrv  service.Officer
	rptSrv  service.Report
}

func initServices(pg *pgxpool.Pool, cache cache.Cache, cfgHash *a2id.HashConfig) services {
	agcRepo := agcr.NewRepo(pg)
	ssnRepo := ssnr.NewRepo(pg)
	accRepo := accr.NewRepo(pg)
	ctzRepo := ctzr.NewRepo(pg)
	catRepo := catr.NewRepo(pg)
	ofcRepo := ofcr.NewRepo(pg)
	txm := service.NewTrxManager(pg)

	return services{
		agcSrv:  agcs.NewService(agcRepo),
		authSrv: auths.NewService(ssnRepo, accRepo, ctzRepo, cfgHash),
		ctzSrv:  ctzs.NewService(ctzRepo),
		catSrv:  cats.NewService(catRepo, cache),
		ofcSrv:  ofcs.NewService(ofcRepo),
		rptSrv:  rpts.NewService(txm),
	}
}

func Run(cfg *config.Config) {
	ctx := context.Background()
	pg, err := pgxpool.New(ctx, cfg.PG.URL)
	rds := redis.NewClient(cfg.Redis.Options)

	if err != nil {
		log.Fatal(fmt.Errorf("[ERROR] app.Run: %w", err))
	}

	defer pg.Close()

	jwtm := jwt.NewJWTManager(cfg.JWT.Issuer, cfg.JWT.Secret, cfg.JWT.Duration)
	cfgHash := a2id.NewHashConfig(cfg.A2ID.Threads, cfg.A2ID.Iter, cfg.A2ID.Memory, cfg.A2ID.KeyLen, cfg.A2ID.SaltLen)

	cache := cache.NewRedisCache(rds)
	services := initServices(pg, cache, cfgHash)

	httpServer := gin.Default()
	router.RegisterMainRouter(httpServer, services.authSrv, services.agcSrv, services.ctzSrv, services.catSrv, services.ofcSrv, cfg, jwtm)

	httpServer.Run(":" + cfg.App.Port)
}
