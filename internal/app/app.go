package app

import (
	"context"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/wargareport-api/internal/config"
	accr "github.com/sronnaim/wargareport-api/internal/repo/account"
	agcr "github.com/sronnaim/wargareport-api/internal/repo/agency"
	"github.com/sronnaim/wargareport-api/internal/repo/citizen"
	ssnr "github.com/sronnaim/wargareport-api/internal/repo/session"
	"github.com/sronnaim/wargareport-api/internal/router"
	"github.com/sronnaim/wargareport-api/internal/service"
	agcs "github.com/sronnaim/wargareport-api/internal/service/agency"
	auths "github.com/sronnaim/wargareport-api/internal/service/auth"
	ctzs "github.com/sronnaim/wargareport-api/internal/service/citizen"
	"github.com/sronnaim/wargareport-api/pkg/a2id"
	"github.com/sronnaim/wargareport-api/pkg/jwt"
)

type services struct {
	agcSrv  service.Agency
	authSrv service.Auth
	ctzSrv  service.Citizen
}

func initServices(pg *pgxpool.Pool, jwtm jwt.JWTManager, cfgHash *a2id.HashConfig) services {
	agcRepo := agcr.NewRepo(pg)
	ssnRepo := ssnr.NewRepo(pg)
	accRepo := accr.NewRepo(pg)
	ctzRepo := citizen.NewRepo(pg)

	return services{
		agcSrv:  agcs.NewService(agcRepo),
		authSrv: auths.NewService(ssnRepo, accRepo, cfgHash),
		ctzSrv:  ctzs.NewService(ctzRepo),
	}
}

func Run(cfg *config.Config) {
	ctx := context.Background()
	pg, err := pgxpool.New(ctx, cfg.PG.URL)

	if err != nil {
		log.Fatal(fmt.Errorf("app - Run - postgres.New: %w", err))
	}

	defer pg.Close()

	jwtm := jwt.NewJWTManager(cfg.JWT.Issuer, cfg.JWT.Secret, cfg.JWT.Duration)
	cfgHash := a2id.NewHashConfig(cfg.A2ID.Threads, cfg.A2ID.Iter, cfg.A2ID.Memory, cfg.A2ID.KeyLen, cfg.A2ID.SaltLen)

	services := initServices(pg, jwtm, cfgHash)

	httpServer := gin.Default()
	router.RegisterMainRouter(httpServer, services.authSrv, services.agcSrv, services.ctzSrv, cfg, jwtm)

	httpServer.Run(":" + cfg.App.Port)
}
