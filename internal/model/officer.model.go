package model

import (
	"time"
	"uuid"
)

type Officer struct {
	Account
	FullName      string     `db:"full_name"`
	Level         string     `db:"level"`
	Phone         string     `db:"phone"`
	BadgeID       string     `db:"badge_id"`
	AgencyID      uuid.UUID  `db:"agency_id"`
	DeactivatedAt *time.Time `db:"deactivated_at"`
}

type Level string

const (
	LevelLead    Level = "lead"
	LevelOfficer Level = "officer"
)

func (l Level) Valid() bool {
	switch l {
	case LevelLead, LevelOfficer:
		return true
	}

	return false
}
