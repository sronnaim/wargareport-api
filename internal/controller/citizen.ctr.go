package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/service"
	r "github.com/sronnaim/wargareport-api/internal/utils/response"
	"github.com/sronnaim/wargareport-api/pkg/a2id"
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
	id := ctx.Param("id")

	c, err := ctl.ctzSrv.GetProfile(ctx.Request.Context(), id)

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

func (ctl CitizenController) RegisterCitizen(a2id *a2id.HashConfig) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var c dto.CreateCitizenBody
		err := ctx.ShouldBindBodyWithJSON(&c)

		if err != nil {
			r.AbortWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
			return
		}

		err = ctl.ctzSrv.RegisterCitizen(ctx.Request.Context(), a2id, c)

		if err != nil {
			if errors.Is(err, apierror.ErrDuplicateEmail) || errors.Is(err, apierror.ErrDuplicatePhone) || errors.Is(err, apierror.ErrDuplicateCitizenNIK) {
				r.AbortWithError(ctx, http.StatusConflict, err.Error())
				return
			}

			r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
			return
		}

		r.RespondWithData(ctx, http.StatusCreated, "register success", nil)
	}
}
