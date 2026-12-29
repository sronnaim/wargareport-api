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

type OfficerController struct {
	ofcSrv service.Officer
}

func NewOfficerController(ofcSrv service.Officer) OfficerController {
	return OfficerController{
		ofcSrv: ofcSrv,
	}
}

func (ctl OfficerController) RegisterOfficer(a2id *a2id.HashConfig) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var ob dto.CreateOfficerBody

		if err := ctx.ShouldBindBodyWithJSON(&ob); err != nil {
			r.AbortWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
			return
		}

		o, err := ctl.ofcSrv.Register(ctx.Request.Context(), ob, a2id)

		if err != nil {
			if errors.Is(err, apierror.ErrDuplicateEmail) || errors.Is(err, apierror.ErrDuplicateOfficerBadge) {
				r.AbortWithError(ctx, http.StatusConflict, err.Error())
				return
			}

			if errors.Is(err, apierror.ErrAgencyNotFound) {
				r.AbortWithError(ctx, http.StatusNotFound, err.Error())
				return
			}

			r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
			return
		}

		r.RespondWithData(ctx, http.StatusCreated, "ok", o)
	}
}
