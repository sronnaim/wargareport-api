package model

import (
	"time"
	"uuid"
)

type Report struct {
	ID         string    `db:"id"`
	Title      string    `db:"title"`
	Details    string    `db:"details"`
	IsAnon     bool      `db:"is_anon"`
	DistrictID uuid.UUID `db:"district_id"`
	CategoryID uint16    `db:"category_id"`
	Address    string    `db:"address"`
	Long       float64   `db:"long"`
	Lat        float64   `db:"lat"`

	Fullname string  `db:"fullname"`
	Email    string  `db:"email"`
	Phone    *string `db:"phone"`

	StatusID   uint16         `db:"status_id"`
	EmailAlert bool           `db:"email_alert"`
	SMSAlert   bool           `db:"sms_alert"`
	CitizenID  uuid.UUID      `db:"citizen_id"`
	OfficerID  *uuid.UUID     `db:"officer_id"`
	AgencyID   *uuid.UUID     `db:"agency_id"`
	Priority   ReportPriority `db:"priority"`
	DueAt      *time.Time     `db:"due_at"`

	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

type ReportPriority string

const (
	PriorityHigh   ReportPriority = "high"
	PriorityNormal ReportPriority = "normal"
	PriorityLow    ReportPriority = "low"
)

func (p ReportPriority) Valid() bool {
	switch p {
	case PriorityHigh, PriorityNormal, PriorityLow:
		return true
	}

	return false
}
