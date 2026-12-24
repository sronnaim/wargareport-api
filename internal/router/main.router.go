package router

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/wargareport-api/internal/middleware"
	"github.com/sronnaim/wargareport-api/internal/pkg/a2id"
	"github.com/sronnaim/wargareport-api/internal/pkg/jwt"
	"github.com/sronnaim/wargareport-api/internal/repo"
	"github.com/sronnaim/wargareport-api/internal/service"
)

func NewAPIRouter(dbconn *pgxpool.Pool) (*gin.Engine, error) {
	iss := os.Getenv("JWT_ISSUER")
	if iss == "" {
		return nil, errors.New("JWT_ISSUER required")
	}

	sec := os.Getenv("JWT_SECRET")
	if sec == "" {
		return nil, errors.New("JWT_SECRET required")
	}

	cr := repo.NewCitizenRepo(dbconn)
	sr := repo.NewSessionRepo(dbconn)
	ar := repo.NewAccRepo(dbconn)

	jm := jwt.NewJWTManager(iss, sec, time.Minute*10)

	cs := service.NewCitizenService(cr)
	as := service.NewAuthService(sr, ar, a2id.NewRecommendedHashConfig())

	allowedOrigins, err := getAllowedOrigins()
	if err != nil {
		return nil, err
	}

	cfgCors := middleware.CorsConfig{
		AllowedOrigins: allowedOrigins,
		AllowedMethods: []string{http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodPost, http.MethodDelete},
		AllowedHeaders: []string{"Authorization", "x-permission", "Content-Type"},
	}

	r := gin.Default()

	r.Use(middleware.Cors(cfgCors))
	initAuthRouter(r, as, cs, jm)
	initCitizenRouter(r, cs)
	initAgencyRouter(r, dbconn, jm, as)

	return r, nil
}

func getAllowedOrigins() ([]string, error) {
	allowedOrigins := strings.Split(os.Getenv("ALLOWED_ORIGINS"), " ")

	if len(allowedOrigins) == 0 {
		return nil, errors.New("ALLOWED_ORIGINS required")
	}

	return allowedOrigins, nil
}
