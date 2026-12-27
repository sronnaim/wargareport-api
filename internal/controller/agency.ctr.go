package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/service"
	r "github.com/sronnaim/wargareport-api/internal/utils/response"
)

type AgencyController struct {
	agcServ service.Agency
}

func NewAgencyController(agcSrv service.Agency) AgencyController {
	return AgencyController{
		agcServ: agcSrv,
	}
}

func (c AgencyController) CreateAgency(ctx *gin.Context) {
	var b dto.CreateAgencyBody
	if err := ctx.ShouldBindBodyWithJSON(&b); err != nil {
		r.RespondWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		return
	}

	if err := c.agcServ.CreateAgency(ctx.Request.Context(), b); err != nil {
		if errors.Is(err, apierror.ErrDuplicateEmail) || errors.Is(err, apierror.ErrDuplicateAgencyName) {
			r.RespondWithError(ctx, http.StatusConflict, err.Error())
			return
		}

		r.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusCreated, "agency creation success", nil)
}

func (c AgencyController) GetAgencies(ctx *gin.Context) {
	var q dto.FindAgenciesQuery
	if err := ctx.ShouldBindQuery(&q); err != nil {
		r.RespondWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		ctx.Abort()
		return
	}

	agencies, err := c.agcServ.GetAgencies(ctx.Request.Context(), q)

	if err != nil {
		r.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		ctx.Abort()
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "OK", agencies)
}
