package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/service"
	r "github.com/sronnaim/wargareport-api/internal/utils/response"
	"github.com/sronnaim/wargareport-api/pkg/jwt"
)

type CitizenController struct {
	ctzSrv service.Citizen
}

func NewCitizenController(ctzSrv service.Citizen) CitizenController {
	return CitizenController{
		ctzSrv: ctzSrv,
	}
}

func (ctl CitizenController) GetCitizenProfile(ctx *gin.Context) {
	claims, ok := ctx.Get("claims")

	if !ok {
		r.AbortWithError(ctx, http.StatusForbidden, "forbidden")
		return
	}

	c, err := ctl.ctzSrv.GetProfile(ctx.Request.Context(), claims.(jwt.Claims).Subject)

	if err != nil {
		if errors.Is(err, apierror.ErrResourceNotFound) {
			r.AbortWithError(ctx, http.StatusNotFound, "citizen does not exist")
			return
		}

		r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "ok", c)
}
