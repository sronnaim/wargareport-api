package router

import (
	"github.com/gin-gonic/gin"
	"github.com/sronnaim/wargareport-api/internal/controller"
	"github.com/sronnaim/wargareport-api/internal/middleware"
	"github.com/sronnaim/wargareport-api/internal/pkg/jwt"
	"github.com/sronnaim/wargareport-api/internal/service"
)

func initAuthRouter(r *gin.Engine, as service.AuthService, cs service.CitizenService, jm jwt.JWTManager) {
	ac := controller.NewAuthController(as, cs, jm)

	g := r.Group("/auth")

	g.POST("/", ac.AuthPOSTHandler)
	g.DELETE("/", middleware.RequireAuth(jm, as), ac.AuthDELHandler)

	g.POST("/new", ac.AuthNewPOSTHandler)
}
