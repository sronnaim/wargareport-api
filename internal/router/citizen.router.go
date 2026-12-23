package router

import (
	"github.com/gin-gonic/gin"
	"github.com/sronnaim/wargareport-api/internal/controller"
	"github.com/sronnaim/wargareport-api/internal/service"
)

func initCitizenRouter(r *gin.Engine, cs service.CitizenService) {
	ac := controller.NewCitizenController(cs)

	g := r.Group("/citizens")

	g.GET("/:id", ac.CitizensIDGETHandler)
}
