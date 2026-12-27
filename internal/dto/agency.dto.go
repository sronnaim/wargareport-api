package dto

import (
	"time"
)

type CreateAgencyBody struct {
	Name           string  `json:"name" binding:"required"`
	Jurisdiction   string  `json:"jurisdiction" binding:"required"`
	Phone          string  `json:"phone" binding:"required,e164"`
	Email          string  `json:"email" binding:"required,email"`
	Address        string  `json:"address" binding:"required"`
	AvgResponseDay float32 `json:"avgResponseDay"`
}

type FindAgenciesQuery struct {
	Query  string `form:"q"`
	Limit  uint8  `form:"limit,default=10" binding:"min=1,max=50"`
	Offset uint   `form:"offset,default=0"`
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
