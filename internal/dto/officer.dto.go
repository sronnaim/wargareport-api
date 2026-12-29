package dto

import "time"

type CreateOfficerBody struct {
	Email    string  `json:"email" binding:"required,email,lowercase"`
	FullName string  `json:"fullName" binding:"required,min=3"`
	Phone    string  `json:"phone" binding:"required,e164"`
	AgencyID string  `json:"agencyId" binding:"required,uuid"`
	BadgeID  *string `json:"badgeId" binding:"omitempty,len=15"`
	Level    string  `json:"level" binding:"required,oneof=lead officer"`
}

type CreateOfficerRes struct {
	Officer
	Pwd string `json:"password"`
}

type Officer struct {
	Account
	FullName      string     `json:"fullName"`
	Level         string     `json:"level"`
	BadgeID       string     `json:"badgeId"`
	AgencyID      string     `json:"agencyId"`
	DeactivatedAt *time.Time `json:"deactivatedAt"`
}
