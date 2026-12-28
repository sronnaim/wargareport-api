package dto

import (
	"time"
)

type CreateCategoryBody struct {
	Name            string  `json:"name" binding:"required,min=3"`
	Label           string  `json:"label" binding:"required,min=3"`
	Description     string  `json:"description" binding:"required,min=5"`
	SLAHours        uint8   `json:"slaHours" binding:"required,gte=1,lte=168"`
	DefaultAgencyID *string `json:"defaultAgencyId" binding:"omitempty,uuid"`
	Icon            string  `json:"icon" binding:"required,oneof=general water light trash tree sound building"`
}

type UpdateCategoryBody struct {
	Name            *string `json:"name" binding:"omitempty,min=3"`
	Label           *string `json:"label" binding:"omitempty,min=3"`
	Description     *string `json:"description" binding:"omitempty,min=5"`
	SLAHours        *uint8  `json:"slaHours" binding:"omitempty,gte=1,lte=168"`
	DefaultAgencyID *string `json:"defaultAgencyId" binding:"omitempty,uuid"`
	Icon            *string `json:"icon" binding:"omitempty,oneof=general water light trash tree sound building"`
}

type FindCategoryQuery struct {
	Query  string `form:"q"`
	Limit  uint8  `form:"limit,default=8" binding:"gte=1,lte=50"`
	Offset uint   `form:"offset,default=0"`
}

type Category struct {
	ID              uint8      `json:"id"`
	Name            string     `json:"name"`
	Label           string     `json:"label"`
	Description     string     `json:"description"`
	SLAHours        uint8      `json:"slaHours"`
	DefaultAgencyID *string    `json:"defaultAgencyId"`
	Icon            string     `json:"icon"`
	DeactivatedAt   *time.Time `json:"deactivatedAt"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}
