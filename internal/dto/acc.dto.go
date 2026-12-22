package dto

import m "github.com/sronnaim/wargareport-api/internal/model"

type CreateAccBody struct {
	Email string    `json:"email" binding:"required,email"`
	Pwd   string    `json:"password" binding:"required"`
	Role  m.AccRole `json:"role" binding:"required"`
}
