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
	ags service.AgencyService
}

func NewAgencyController(ags service.AgencyService) AgencyController {
	return AgencyController{
		ags: ags,
	}
}

func (agc AgencyController) AgenciesPOSTHandler(ctx *gin.Context) {
	var b dto.CreateAgencyBody
	if err := ctx.ShouldBindBodyWithJSON(&b); err != nil {
		r.RespondWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		return
	}

	if err := agc.ags.CreateAgency(ctx.Request.Context(), b); err != nil {
		if errors.Is(err, apierror.ErrDuplicateEmail) || errors.Is(err, apierror.ErrDuplicateAgencyName) {
			r.RespondWithError(ctx, http.StatusConflict, err.Error())
			return
		}

		r.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusCreated, "agency creation success", nil)
}
