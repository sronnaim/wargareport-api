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
		r.AbortWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		return
	}

	if err := c.agcServ.CreateAgency(ctx.Request.Context(), b); err != nil {
		if errors.Is(err, apierror.ErrDuplicateEmail) || errors.Is(err, apierror.ErrDuplicateAgencyName) {
			r.AbortWithError(ctx, http.StatusConflict, err.Error())
			return
		}

		r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusCreated, "agency creation success", nil)
}

func (c AgencyController) GetAgencies(ctx *gin.Context) {
	var q dto.FindAgenciesQuery
	if err := ctx.ShouldBindQuery(&q); err != nil {
		r.AbortWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		ctx.Abort()
		return
	}

	agencies, err := c.agcServ.GetAgencies(ctx.Request.Context(), q)

	if err != nil {
		r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
		ctx.Abort()
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "ok", agencies)
}

func (c AgencyController) UpdateAgency(ctx *gin.Context) {
	id := ctx.Param("id")
	var u dto.UpdateAgencyBody

	if err := ctx.ShouldBindBodyWithJSON(&u); err != nil {
		r.AbortWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		return
	}

	if err := c.agcServ.UpdateAgency(ctx.Copy().Request.Context(), id, u); err != nil {
		if errors.Is(err, apierror.ErrAgencyNotFound) {
			r.AbortWithError(ctx, http.StatusNotFound, err.Error())
			return
		}

		r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "update success", nil)
}

func (c AgencyController) GetAgency(ctx *gin.Context) {
	id := ctx.Param("id")

	a, err := c.agcServ.GetAgencyByID(ctx.Request.Context(), id)

	if err != nil {
		if errors.Is(err, apierror.ErrAgencyNotFound) {
			r.AbortWithError(ctx, http.StatusNotFound, err.Error())
			return
		}

		if errors.Is(err, apierror.ErrDuplicateAgencyName) || errors.Is(err, apierror.ErrDuplicateEmail) {
			r.AbortWithError(ctx, http.StatusConflict, err.Error())
			return
		}

		r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "ok", a)
}
