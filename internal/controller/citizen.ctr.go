package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/service"
	r "github.com/sronnaim/wargareport-api/internal/utils/response"
)

type CitizenController struct {
	cs service.CitizenService
}

func NewCitizenController(cs service.CitizenService) CitizenController {
	return CitizenController{
		cs: cs,
	}
}

func (cc CitizenController) CitizensIDGETHandler(ctx *gin.Context) {
	id := ctx.Param("id")

	c, err := cc.cs.GetProfile(ctx.Request.Context(), id)

	if err != nil {
		if errors.Is(err, apierror.ErrCitizenNotFound) {
			r.RespondWithError(ctx, http.StatusNotFound, "user does not exist")
			return
		}

		r.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "ok", c)
}
