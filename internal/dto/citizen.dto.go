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
	FullName   string     `json:"fullName"`
	Phone      string     `json:"phone"`
	Avatar     *string    `json:"avatar"`
	NIK        *string    `json:"nik"`
	UpdatedAt  time.Time  `json:"updatedAt"`
	NotifsPref NotifsPref `json:"notifsPreference"`
}

type NotifsPref struct {
	Status bool `json:"status"`
	Urgent bool `json:"urgent"`
	Weekly bool `json:"weekly"`
}
