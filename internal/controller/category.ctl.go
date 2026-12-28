package controller

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	"github.com/sronnaim/wargareport-api/internal/service"
	r "github.com/sronnaim/wargareport-api/internal/utils/response"
)

type CategoryController struct {
	catSrv service.Category
}

func NewCategoryController(catSrv service.Category) CategoryController {
	return CategoryController{
		catSrv: catSrv,
	}
}

func (ctl CategoryController) AddCategory(ctx *gin.Context) {
	var cb dto.CreateCategoryBody

	if err := ctx.ShouldBindBodyWithJSON(&cb); err != nil {
		r.AbortWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		return
	}

	if err := ctl.catSrv.Add(ctx.Request.Context(), cb); err != nil {
		if errors.Is(err, apierror.ErrDuplicateCategoryLabel) || errors.Is(err, apierror.ErrDuplicateCategoryName) {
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

	r.RespondWithData(ctx, http.StatusCreated, "category added", nil)
}

func (ctl CategoryController) GetCategories(ctx *gin.Context) {
	var q dto.FindCategoryQuery

	if err := ctx.ShouldBindQuery(&q); err != nil {
		r.AbortWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		return
	}

	cs, err := ctl.catSrv.GetMany(ctx.Request.Context(), q)

	if err != nil {
		r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "ok", cs)
}

func (ctl CategoryController) GetCategory(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || id < 1 {
		r.AbortWithError(ctx, http.StatusBadRequest, "invalid category id")
		return
	}

	cat, err := ctl.catSrv.GetOne(ctx, uint8(id))

	if err != nil {
		if errors.Is(err, apierror.ErrCategoryNotFound) {
			r.AbortWithError(ctx, http.StatusNotFound, err.Error())
			return
		}

		r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "ok", cat)
}

func (ctl CategoryController) UpdateCategory(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || id < 1 {
		r.AbortWithError(ctx, http.StatusBadRequest, "invalid category id")
		return
	}
	var ub dto.UpdateCategoryBody

	if err := ctx.ShouldBindBodyWithJSON(&ub); err != nil {
		r.AbortWithError(ctx, http.StatusBadRequest, apierror.GetFirstValidationErrorMsg(err))
		return
	}

	if err := ctl.catSrv.UpdateOne(ctx.Request.Context(), uint8(id), ub); err != nil {
		if errors.Is(err, apierror.ErrAgencyNotFound) {
			r.AbortWithError(ctx, http.StatusNotFound, err.Error())
			return
		}

		if errors.Is(err, apierror.ErrDuplicateCategoryLabel) || errors.Is(err, apierror.ErrDuplicateCategoryName) {
			r.AbortWithError(ctx, http.StatusConflict, err.Error())
			return
		}

		r.AbortWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "update success", nil)
}
