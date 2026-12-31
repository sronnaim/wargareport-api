package dto

import (
	"mime/multipart"
	"time"
)

type CreateReportForm struct {
	Title      string  `form:"title" binding:"required,min=5,max=50"`
	DistrictID string  `form:"disctrictId" binding:"required"`
	Details    string  `form:"details" binding:"required,min=15,max=100"`
	CategoryID int16   `form:"categoryId" binding:"required"`
	IsAnon     bool    `form:"isAnon" binding:"required"`
	Address    string  `form:"address" binding:"required,min=5,max=200"`
	Lat        float64 `form:"lat" binding:"required,latitude"`
	Long       float64 `form:"long" binding:"required,longitude"`
	FullName   string  `form:"fullName" binding:"required,min=3"`
	Email      string  `form:"email" binding:"required,email"`
	Phone      *string `form:"phone" binding:"required_if=SMSAlert true,omitempty,e164"`

	EvidenceDescs []string                `form:"evidenceDescriptions" binding:"required,min=1,dive,required,min=3,max=100"`
	Files         []*multipart.FileHeader `form:"files" binding:"required,min=1,max=4"`

	StatusID   uint16 `form:"statusId" binding:"required"`
	EmailAlert bool   `form:"emailAlert" binding:"required"`
	SMSAlert   bool   `form:"smsAlert" binding:"required"`
}

type Report struct {
	ID         string  `json:"id"`
	Title      string  `json:"title"`
	Details    string  `json:"details"`
	IsAnon     bool    `json:"isAnon"`
	DistrictID string  `json:"disctrictId"`
	CategoryID uint16  `json:"categoryId"`
	Address    string  `json:"address"`
	Long       float64 `json:"long"`
	Lat        float64 `json:"lat"`

	Fullname string  `json:"fullName"`
	Email    string  `json:"email"`
	Phone    *string `json:"phone"`

	StatusID   uint16     `json:"statusId"`
	EmailAlert bool       `json:"emailAlert"`
	SMSAlert   bool       `json:"smsAlert"`
	CitizenID  string     `json:"citizenId"`
	OfficerID  *string    `json:"officerId"`
	AgencyID   *string    `json:"agencyId"`
	Priority   string     `json:"priority"`
	DueAt      *time.Time `json:"dueAt"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
