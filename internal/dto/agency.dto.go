package dto

import (
	"time"
)

type CreateAgencyBody struct {
	Name           string  `json:"name" binding:"required,min=3"`
	Jurisdiction   string  `json:"jurisdiction" binding:"required,min=10"`
	Phone          string  `json:"phone" binding:"required,e164"`
	Email          string  `json:"email" binding:"required,email,lowercase"`
	Address        string  `json:"address" binding:"required"`
	AvgResponseDay float32 `json:"avgResponseDay" binding:"gte=0,lte=7"`
}

type FindAgenciesQuery struct {
	Query  string `form:"q"`
	Limit  uint8  `form:"limit,default=10" binding:"gte=1,lte=50"`
	Offset uint   `form:"offset,default=0"`
}

type UpdateAgencyBody struct {
	Name           *string  `json:"name" binding:"omitempty,min=3"`
	Jurisdiction   *string  `json:"jurisdiction" binding:"omitempty,min=10"`
	Phone          *string  `json:"phone" binding:"omitempty,e164"`
	Email          *string  `json:"email" binding:"omitempty,email,lowercase"`
	Address        *string  `json:"address" binding:"omitempty"`
	AvgResponseDay *float32 `json:"avgResponseDay" binding:"omitempty,gte=0,lte=7"`
}

type Agency struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Jurisdiction   string    `json:"jurisdiction"`
	Phone          string    `json:"phone"`
	Email          string    `json:"email"`
	Address        string    `json:"address"`
	AvgResponseDay float32   `json:"avgResponseDay"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}
