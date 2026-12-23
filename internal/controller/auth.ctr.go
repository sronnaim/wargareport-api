package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/pkg/jwt"
	"github.com/sronnaim/wargareport-api/internal/service"
	r "github.com/sronnaim/wargareport-api/internal/utils/response"
)

type AuthController struct {
	as service.AuthService
	cs service.CitizenService
	jm jwt.JWTManager
}

func NewAuthController(as service.AuthService, cs service.CitizenService, jm jwt.JWTManager) AuthController {
	return AuthController{
		as: as,
		cs: cs,
		jm: jm,
	}
}

func (ac AuthController) AuthNewPOSTHandler(ctx *gin.Context) {
	var c dto.CreateCitizenBody
	err := ctx.ShouldBindBodyWithJSON(&c)

	if err != nil {
		r.RespondWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		return
	}

	err = ac.cs.RegisterCitizen(ctx.Request.Context(), c)

	if err != nil {
		if errors.Is(err, apierror.ErrDuplicateEmail) || errors.Is(err, apierror.ErrDuplicatePhone) || errors.Is(err, apierror.ErrDuplicateNIK) {
			r.RespondWithError(ctx, http.StatusConflict, err.Error())
			return
		}

		r.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusCreated, "register success", nil)
}

func (ac AuthController) AuthPOSTHandler(ctx *gin.Context) {
	var b dto.LoginBody
	if err := ctx.ShouldBindBodyWithJSON(&b); err != nil {
		r.RespondWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		return
	}

	jwt, err := ac.as.Login(ctx.Request.Context(), ac.jm, b)

	if err != nil {
		if errors.Is(err, apierror.ErrAccNotFound) || errors.Is(err, apierror.ErrInvalidCred) {
			r.RespondWithError(ctx, http.StatusUnauthorized, err.Error())
			return
		}

		r.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusCreated, "login success", gin.H{
		"token": jwt,
	})
}

func (ac AuthController) AuthDELHandler(ctx *gin.Context) {
	jwt, exists := ctx.Get("jwt")

	if !exists {
		r.RespondWithError(ctx, http.StatusUnauthorized, "unauthenticated")
		return
	}

	err := ac.as.Logout(ctx.Request.Context(), jwt.(string))

	if err != nil {
		if errors.Is(err, apierror.ErrUnauthenticated) {
			r.RespondWithError(ctx, http.StatusUnauthorized, err.Error())
			return
		}

		r.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "logout success", nil)
}
