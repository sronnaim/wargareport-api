package dto

import "time"

type CreateCitizenBody struct {
	CreateAccBody
	FullName string  `json:"fullName" binding:"required"`
	Phone    string  `json:"phone" binding:"required,e164"`
	NIK      *string `json:"nik" binding:"omitempty,len=16,numeric"`
}

type Citizen struct {
	Account
	PublicCitizen
	NIK        *string    `json:"nik"`
	UpdatedAt  time.Time  `json:"updatedAt"`
	NotifsPref NotifsPref `json:"notifsPreference"`
}

type PublicCitizen struct {
	Account
	FullName string  `json:"fullName"`
	Phone    string  `json:"phone"`
	Avatar   *string `json:"avatar"`
}

type NotifsPref struct {
	Status bool `json:"status"`
	Urgent bool `json:"urgent"`
	Weekly bool `json:"weekly"`
}

type UpdateCitizenBody struct {
	FullName *string `json:"fullName" binding:"omitempty,min=3"`
	Phone    *string `json:"phone" binding:"omitempty,e164"`
	NIK      *string `json:"nik" binding:"omitempty,len=16,numeric"`
	Status   *bool   `json:"status" binding:"omitempty"`
	Urgent   *bool   `json:"urgent" binding:"omitempty"`
	Weekly   *bool   `json:"weekly" binding:"omitempty"`
}

type UpdatePasswordBody struct {
	PwdOld string `json:"oldPassword" binding:"required"`
	PwdNew string `json:"newPassword" binding:"required,min=8"`
}
