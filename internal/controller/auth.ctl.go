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
		r.AbortWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		return
	}

	jwt, err := ctl.authSrv.Login(ctx.Request.Context(), ctl.jwtm, b)

	if err != nil {
		if errors.Is(err, apierror.ErrAccNotFound) {
			r.AbortWithError(ctx, http.StatusNotFound, err.Error())
			return
		}

		if errors.Is(err, apierror.ErrInvalidCred) {
			r.AbortWithError(ctx, http.StatusUnauthorized, err.Error())
			return
		}

		r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusCreated, "login success", gin.H{
		"token": jwt,
	})
}

func (ctl AuthController) Logout(ctx *gin.Context) {
	jwt, exists := ctx.Get("jwt")

	if !exists {
		r.AbortWithError(ctx, http.StatusUnauthorized, "unauthenticated")
		return
	}

	if err := ctl.authSrv.Logout(ctx.Request.Context(), jwt.(string)); err != nil {
		if errors.Is(err, apierror.ErrUnauthenticated) {
			r.AbortWithError(ctx, http.StatusUnauthorized, err.Error())
			return
		}

		r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "logout success", nil)
}

func (ctl AuthController) RegisterCitizen(a2id *a2id.HashConfig) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var c dto.CreateCitizenBody
		err := ctx.ShouldBindBodyWithJSON(&c)

		if err != nil {
			r.AbortWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
			return
		}

		err = ctl.authSrv.RegisterCitizen(ctx.Request.Context(), a2id, c)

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

func (ctl AuthController) UpdatePassword(ctx *gin.Context) {
	claims, ok := ctx.Get("claims")
	if !ok {
		r.AbortWithError(ctx, http.StatusUnauthorized, "unauthenticated")
		return
	}

	var b dto.UpdatePasswordBody
	if err := ctx.ShouldBindBodyWithJSON(&b); err != nil {
		r.AbortWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		return
	}

	if err := ctl.authSrv.UpdatePassword(ctx, claims.(jwt.Claims).Subject, b); err != nil {
		if errors.Is(err, apierror.ErrAccNotFound) {
			r.AbortWithError(ctx, http.StatusNotFound, err.Error())
			return
		}

		if errors.Is(err, apierror.ErrInvalidCred) {
			r.AbortWithError(ctx, http.StatusBadRequest, err.Error())
			return
		}

		r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}
}
