package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/wargareport-api/internal/controller"
	"github.com/sronnaim/wargareport-api/internal/middleware"
	"github.com/sronnaim/wargareport-api/internal/pkg/jwt"
	"github.com/sronnaim/wargareport-api/internal/repo"
	"github.com/sronnaim/wargareport-api/internal/service"
)

func initAgencyRouter(r *gin.Engine, db *pgxpool.Pool, jm jwt.JWTManager, as service.AuthService) {
	agr := repo.NewAgencyRepo(db)
	ags := service.NewAgencyService(agr)
	agc := controller.NewAgencyController(ags)
	g := r.Group("/agencies")

	g.POST("/", middleware.RequireAuth(jm, as), middleware.RequireAdmin(), agc.AgenciesPOSTHandler)
}
