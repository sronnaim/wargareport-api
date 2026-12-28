package router

import (
	"github.com/gin-gonic/gin"
	"github.com/sronnaim/wargareport-api/internal/config"
	"github.com/sronnaim/wargareport-api/internal/controller"
	"github.com/sronnaim/wargareport-api/internal/middleware"
	"github.com/sronnaim/wargareport-api/internal/service"
	"github.com/sronnaim/wargareport-api/pkg/a2id"
	"github.com/sronnaim/wargareport-api/pkg/jwt"
)

func initAgencyRouter(r *gin.RouterGroup, agcSrv service.Agency, authSrv service.Auth, jwtm jwt.JWTManager) {
	agcCtl := controller.NewAgencyController(agcSrv)
	g := r.Group("/agencies")

	g.GET("/", agcCtl.GetAgencies)
	g.POST("/", middleware.RequireAuth(jwtm, authSrv), middleware.RequireAdmin(), agcCtl.CreateAgency)

	g.GET("/:id", agcCtl.GetAgency)
	g.PATCH("/:id", middleware.RequireAuth(jwtm, authSrv), middleware.RequireAdmin(), agcCtl.UpdateAgency)
}

func initAuthRouter(r *gin.RouterGroup, authSrv service.Auth, jwtm jwt.JWTManager) {
	authCtl := controller.NewAuthController(authSrv, jwtm)

	g := r.Group("/auth")

	g.POST("/login", authCtl.Login)
	g.DELETE("/logout", middleware.RequireAuth(jwtm, authSrv), authCtl.Logout)
}

func initCitizenRouter(r *gin.RouterGroup, ctzSrv service.Citizen, a2id *a2id.HashConfig) {
	ctzCtl := controller.NewCitizenController(ctzSrv)

	g := r.Group("/citizens")

	g.POST("/", ctzCtl.RegisterCitizen(a2id))
	g.GET("/:id", ctzCtl.GetCitizenProfile)
}

func initCategoryRouter(r *gin.RouterGroup, catSrv service.Category, authSrv service.Auth, jwtm jwt.JWTManager) {
	catCtl := controller.NewCategoryController(catSrv)

	g := r.Group("/categories")

	g.GET("/", catCtl.GetCategories)
	g.POST("/", middleware.RequireAuth(jwtm, authSrv), middleware.RequireAdmin(), catCtl.AddCategory)

	g.GET("/:id", catCtl.GetCategory)
	g.PATCH("/:id", middleware.RequireAuth(jwtm, authSrv), middleware.RequireAdmin(), catCtl.UpdateCategory)
}

func RegisterMainRouter(httpServer *gin.Engine, authSrv service.Auth, agcSrv service.Agency, ctzSrv service.Citizen, catSrv service.Category, cfg *config.Config, jwtm jwt.JWTManager) {
	a2id := a2id.NewHashConfig(cfg.A2ID.Threads, cfg.A2ID.Iter, cfg.A2ID.Memory, cfg.A2ID.KeyLen, cfg.A2ID.SaltLen)

	root := httpServer.Group("/", middleware.Cors(middleware.CorsConfig{
		AllowedOrigins: cfg.Cors.AllowedOrigins,
		AllowedMethods: cfg.Cors.AllowedMethods,
		AllowedHeaders: cfg.Cors.AllowedHeaders,
	}))

	initAuthRouter(root, authSrv, jwtm)
	initAgencyRouter(root, agcSrv, authSrv, jwtm)
	initCitizenRouter(root, ctzSrv, a2id)
	initCategoryRouter(root, catSrv, authSrv, jwtm)
}
