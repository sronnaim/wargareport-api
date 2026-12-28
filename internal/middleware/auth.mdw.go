package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/model"
	"github.com/sronnaim/wargareport-api/internal/service"
	r "github.com/sronnaim/wargareport-api/internal/utils/response"
	"github.com/sronnaim/wargareport-api/pkg/jwt"
)

func RequireAuth(jwtm jwt.JWTManager, authSrv service.Auth) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		parts := strings.Split(ctx.GetHeader("Authorization"), " ")

		if parts[0] != "Bearer" || len(parts) != 2 {
			r.AbortWithError(ctx, http.StatusUnauthorized, "unauthenticated")
			ctx.Abort()
			return
		}

		if err := authSrv.Verify(ctx.Request.Context(), parts[1]); err != nil {
			if errors.Is(err, apierror.ErrUnauthenticated) {
				r.AbortWithError(ctx, http.StatusUnauthorized, err.Error())
				ctx.Abort()
				return
			}

			r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
			ctx.Abort()
			return
		}

		claims, err := jwtm.VerifyJWT(parts[1])

		if err != nil {
			if errors.Is(err, apierror.ErrUnauthenticated) {
				authSrv.Logout(ctx, parts[1])
				r.AbortWithError(ctx, http.StatusUnauthorized, err.Error())
				ctx.Abort()
				return
			}

			r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
			ctx.Abort()
			return
		}

		ctx.Set("jwt", parts[1])
		ctx.Set("claims", claims)
		ctx.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		claims, exists := ctx.Get("claims")

		if !exists {
			r.AbortWithError(ctx, http.StatusUnauthorized, "unauthorized")
			ctx.Abort()
			return
		}

		if claims.(jwt.Claims).Role != string(model.RoleAdmin) {
			r.AbortWithError(ctx, http.StatusForbidden, "forbidden")
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}
