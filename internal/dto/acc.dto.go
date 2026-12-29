package dto

import (
	"time"
)

type CreateAccBody struct {
	Email string `json:"email" binding:"required,email,lowercase"`
	Pwd   string `json:"password" binding:"required,min=6"`
}

type Account struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
}
