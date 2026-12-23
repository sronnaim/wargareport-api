package dto

import (
	"uuid"
)

type CreateReportBody struct {
	Title      string    `json:"title"`
	Details    string    `json:"details"`
	IsAnon     bool      `json:"isAnon"`
	DistrictID uuid.UUID `json:"disctrictId"`
	CategoryID uint16    `json:"categoryId"`
	Address    string    `json:"address"`
	Long       float64   `json:"long"`
	Lat        float64   `json:"lat"`

	FullName string  `json:"fullName"`
	Email    string  `json:"email"`
	Phone    *string `json:"phone"`

	StatusID   uint16 `json:"statusId"`
	EmailAlert bool   `json:"emailAlert"`
	SMSAlert   bool   `json:"smsAlert"`
}
