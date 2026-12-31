package controller

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	r "github.com/sronnaim/wargareport-api/internal/utils/response"
	"github.com/sronnaim/wargareport-api/pkg/validation"
)

type ReportController struct {
	fv *validation.FileValidator
}

func NewReportController() ReportController {
	fv := validation.NewFileValidator(
		10<<20,
		map[string][]string{
			"image/jpeg":      {".jpg", ".jpeg"},
			"image/png":       {".png"},
			"video/mp4":       {".mp4", ".mp4v", ".mpg4"},
			"video/quicktime": {".mov", ".qt"},
			"audio/mp4":       {".mp4", ".m4a"},
			"audio/aac":       {".aac", ".m4a"},
		},
	)

	return ReportController{
		fv: fv,
	}
}

func (ctl ReportController) CreateReport(ctx *gin.Context) {
	var rf dto.CreateReportForm
	if err := ctx.ShouldBindWith(&rf, binding.FormMultipart); err != nil {
		r.AbortWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		return
	}

	if len(rf.Files) != len(rf.EvidenceDescs) {
		r.AbortWithError(ctx, http.StatusBadRequest, "evidence files and evidence descriptions length didn't match")
		return
	}

	for _, f := range rf.Files {
		if err := ctl.fv.Validate(f); err != nil {
			r.AbortWithError(ctx, http.StatusUnprocessableEntity, fmt.Sprintf("%v for '%s'", err, f.Filename))
			return
		}
	}

	r.RespondWithData(ctx, http.StatusOK, "ok", nil)
}
