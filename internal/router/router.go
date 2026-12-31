package router

import (
	"github.com/gin-gonic/gin"
	"github.com/sronnaim/wargareport-api/internal/config"
	"github.com/sronnaim/wargareport-api/internal/controller"
	"github.com/sronnaim/wargareport-api/internal/middleware"
	"github.com/sronnaim/wargareport-api/internal/model"
	"github.com/sronnaim/wargareport-api/internal/service"
	"github.com/sronnaim/wargareport-api/pkg/a2id"
	"github.com/sronnaim/wargareport-api/pkg/jwt"
)

func initAgencyRouter(r *gin.RouterGroup, agcSrv service.Agency, authSrv service.Auth, jwtm jwt.JWTManager) {
	agcCtl := controller.NewAgencyController(agcSrv)
	g := r.Group("/agencies")

	g.GET("", agcCtl.GetAgencies)
	g.POST("", middleware.RequireAuth(jwtm, authSrv), middleware.RequireRole(model.RoleAdmin), agcCtl.CreateAgency)

	g.GET(":id", agcCtl.GetAgency)
	g.PATCH(":id", middleware.RequireAuth(jwtm, authSrv), middleware.RequireRole(model.RoleAdmin), agcCtl.UpdateAgency)
}

func initAuthRouter(r *gin.RouterGroup, authSrv service.Auth, jwtm jwt.JWTManager, a2id *a2id.HashConfig) {
	authCtl := controller.NewAuthController(authSrv, jwtm)

	g := r.Group("/auth")

	g.POST("register", authCtl.RegisterCitizen(a2id))
	g.POST("login", authCtl.Login)
	g.DELETE("logout", middleware.RequireAuth(jwtm, authSrv), authCtl.Logout)
	g.PUT("password", middleware.RequireAuth(jwtm, authSrv), middleware.RequireRole(model.RoleCitizen), authCtl.UpdatePassword)
}

func initCitizenRouter(r *gin.RouterGroup, ctzSrv service.Citizen, authSrv service.Auth, jwtm jwt.JWTManager) {
	ctzCtl := controller.NewCitizenController(ctzSrv)

	g := r.Group("/me", middleware.RequireAuth(jwtm, authSrv), middleware.RequireRole(model.RoleCitizen))

	g.GET("", ctzCtl.GetCitizenProfile)
	g.PATCH("", ctzCtl.UpdateCitizenProfile)
	g.PUT("avatar", ctzCtl.UpdateAvatar)
}

func initCategoryRouter(r *gin.RouterGroup, catSrv service.Category, authSrv service.Auth, jwtm jwt.JWTManager) {
	catCtl := controller.NewCategoryController(catSrv)

	g := r.Group("/categories")

	g.GET("", catCtl.GetCategories)
	g.POST("", middleware.RequireAuth(jwtm, authSrv), middleware.RequireRole(model.RoleAdmin), catCtl.AddCategory)

	g.GET(":id", catCtl.GetCategory)
	g.PATCH(":id", middleware.RequireAuth(jwtm, authSrv), middleware.RequireRole(model.RoleAdmin), catCtl.UpdateCategory)
}

func initOfficerRouter(r *gin.RouterGroup, ofcSrv service.Officer, authSrv service.Auth, jwtm jwt.JWTManager, a2id *a2id.HashConfig) {
	ofcCtl := controller.NewOfficerController(ofcSrv)

	g := r.Group("/officers")

	g.POST("", middleware.RequireAuth(jwtm, authSrv), middleware.RequireRole(model.RoleAdmin), ofcCtl.RegisterOfficer(a2id))
}

func initReportRouter(r *gin.RouterGroup, authServ service.Auth, jwtm jwt.JWTManager) {
	rptCtl := controller.NewReportController()

	g := r.Group("/reports")

	g.POST("", middleware.RequireAuth(jwtm, authServ), rptCtl.CreateReport)
}

func RegisterMainRouter(httpServer *gin.Engine, authSrv service.Auth, agcSrv service.Agency, ctzSrv service.Citizen, catSrv service.Category, ofcSrv service.Officer, cfg *config.Config, jwtm jwt.JWTManager) {
	a2id := a2id.NewHashConfig(cfg.A2ID.Threads, cfg.A2ID.Iter, cfg.A2ID.Memory, cfg.A2ID.KeyLen, cfg.A2ID.SaltLen)

	root := httpServer.Group("/", middleware.Cors(middleware.CorsConfig{
		AllowedOrigins: cfg.Cors.AllowedOrigins,
		AllowedMethods: cfg.Cors.AllowedMethods,
		AllowedHeaders: cfg.Cors.AllowedHeaders,
	}))

	initAuthRouter(root, authSrv, jwtm, a2id)
	initAgencyRouter(root, agcSrv, authSrv, jwtm)
	initCitizenRouter(root, ctzSrv, authSrv, jwtm)
	initCategoryRouter(root, catSrv, authSrv, jwtm)
	initOfficerRouter(root, ofcSrv, authSrv, jwtm, a2id)
	initReportRouter(root, authSrv, jwtm)
}
