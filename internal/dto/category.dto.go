package dto

import (
	"time"
	"uuid"
)

type CreateCategoryBody struct {
	Name            string     `json:"name" binding:"required,min=3"`
	Label           string     `json:"label" binding:"required,min=3"`
	Description     string     `json:"description" binding:"required,min=5"`
	SLAHours        uint8      `json:"slaHours" binding:"required,gte=1,lte=168"`
	DefaultAgencyID *uuid.UUID `json:"defaultAgencyId" binding:"omitempty,uuid"`
	Icon            string     `json:"icon" binding:"required,oneof=general water light trash tree sound building"`
}

type FindCategoryQuery struct {
	Query  string `form:"q"`
	Limit  uint8  `form:"limit,default=10" binding:"min=1,max=50"`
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
