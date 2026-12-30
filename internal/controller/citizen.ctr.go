package controller

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"uuid"

	"github.com/gin-gonic/gin"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/service"
	r "github.com/sronnaim/wargareport-api/internal/utils/response"
	"github.com/sronnaim/wargareport-api/pkg/jwt"
	val "github.com/sronnaim/wargareport-api/pkg/validation"
)

type CitizenController struct {
	fv     *val.FileValidator
	ctzSrv service.Citizen
}

func NewCitizenController(ctzSrv service.Citizen) CitizenController {
	fv := val.NewFileValidator(
		500<<10,
		map[string][]string{
			"image/jpeg": {".jpg", ".jpeg"},
			"image/png":  {".png"},
		},
	)

	return CitizenController{
		ctzSrv: ctzSrv,
		fv:     fv,
	}
}

func (ctl CitizenController) GetCitizenProfile(ctx *gin.Context) {
	claims, _ := ctx.Get("claims")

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

func (ctl CitizenController) UpdateCitizenProfile(ctx *gin.Context) {
	claims, _ := ctx.Get("claims")

	var ub dto.UpdateCitizenBody

	if err := ctx.ShouldBindBodyWithJSON(&ub); err != nil {
		r.AbortWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		return
	}

	c, err := ctl.ctzSrv.UpdateProfile(ctx.Request.Context(), claims.(jwt.Claims).Subject, ub)

	if err != nil {
		if errors.Is(err, apierror.ErrCitizenNotFound) {
			r.AbortWithError(ctx, http.StatusNotFound, err.Error())
			return
		}

		if errors.Is(err, apierror.ErrDuplicateEmail) || errors.Is(err, apierror.ErrDuplicateCitizenNIK) || errors.Is(err, apierror.ErrDuplicatePhone) {
			r.AbortWithError(ctx, http.StatusConflict, err.Error())
			return
		}

		r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "profile update success", c)
}

func (ctl CitizenController) UpdateAvatar(ctx *gin.Context) {
	claims, _ := ctx.Get("claims")

	file, err := ctx.FormFile("avatar")

	if err != nil {
		r.AbortWithError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := ctl.fv.Validate(file); err != nil {
		r.AbortWithError(ctx, http.StatusUnprocessableEntity, err.Error())
		return
	}

	filename := uuid.New().String() + filepath.Ext(file.Filename)
	dst := filepath.Join("./uploads/avatars", filename)
	if err := ctx.SaveUploadedFile(file, dst); err != nil {
		log.Println("CitizenController.UpdateAvatar: ", err)
		r.AbortWithError(ctx, http.StatusInternalServerError, "internal server error")
		return
	}

	prevAva, err := ctl.ctzSrv.UpdateAvatar(ctx, claims.(jwt.Claims).Subject, filename)

	if err != nil {
		os.Remove(dst)

		if errors.Is(err, apierror.ErrCitizenNotFound) {
			r.AbortWithError(ctx, http.StatusNotFound, err.Error())
			return
		}

		r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	if prevAva != "" {
		os.Remove(filepath.Join("./uploads/avatars", prevAva))
	}

	r.RespondWithData(ctx, http.StatusOK, "avatar update success", nil)
}
