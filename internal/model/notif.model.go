package model

import (
	"encoding/json"
	"time"
	"uuid"
)

type Notif struct {
	ID             uuid.UUID       `db:"id"`
	CitizenID      uuid.UUID       `db:"citizen_id"`
	Type           NotifType       `db:"type"`
	ReportID       string          `db:"report_id"`
	ReportStatusID uint16          `db:"report_status_id"`
	Title          string          `db:"title"`
	Details        json.RawMessage `db:"details"`
	ReadAt         *time.Time      `db:"read_at"`
	CreatedAt      time.Time       `db:"created_at"`
}

type NotifType string

const (
	StatusNotif NotifType = "status"
	ReplyNotif  NotifType = "reply"
)

func (t NotifType) Valid() bool {
	switch t {
	case StatusNotif, ReplyNotif:
		return true
	}

	return false
}
