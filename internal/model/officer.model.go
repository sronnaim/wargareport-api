package model

import (
	"time"
	"uuid"
)

type Officer struct {
	Account
	FullName      string     `db:"full_name"`
	Level         string     `db:"level"`
	BadgeID       string     `db:"badge_id"`
	AgencyID      uuid.UUID  `db:"agency_id"`
	DeactivatedAt *time.Time `db:"deactivated_at"`
}

type Level int

const (
	LevelLead Level = iota
	LevelOfficer
)

var LevelName = map[Level]string{
	LevelLead:    "lead",
	LevelOfficer: "officer",
}

func (l Level) String() string {
	return LevelName[l]
}
