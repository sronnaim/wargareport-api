package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/service"
	r "github.com/sronnaim/wargareport-api/internal/utils/response"
	"github.com/sronnaim/wargareport-api/pkg/jwt"
)

type AuthController struct {
	authSrv service.Auth
	jwtm    jwt.JWTManager
}

func NewAuthController(authSrv service.Auth, jwtm jwt.JWTManager) AuthController {
	return AuthController{
		authSrv: authSrv,
		jwtm:    jwtm,
	}
}

func (ctl AuthController) Login(ctx *gin.Context) {
	var b dto.LoginBody
	if err := ctx.ShouldBindBodyWithJSON(&b); err != nil {
		r.RespondWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		return
	}

	jwt, err := ctl.authSrv.Login(ctx.Request.Context(), ctl.jwtm, b)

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

func (ctl AuthController) Logout(ctx *gin.Context) {
	jwt, exists := ctx.Get("jwt")

	if !exists {
		r.RespondWithError(ctx, http.StatusUnauthorized, "unauthenticated")
		return
	}

	err := ctl.authSrv.Logout(ctx.Request.Context(), jwt.(string))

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
