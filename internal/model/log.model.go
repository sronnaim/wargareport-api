package model

import (
	"encoding/json"
	"time"
	"uuid"
)

type ActionLog struct {
	ID           uuid.UUID       `db:"id"`
	ReportID     string          `db:"report_id"`
	ActorID      uuid.UUID       `db:"actor_id"`
	Title        string          `db:"title"`
	Type         EventType       `db:"type"`
	FromStatusID *uint16         `db:"from_status_id"`
	ToStatusID   *uint16         `db:"to_status_id"`
	IsPublic     bool            `db:"is_public"`
	Details      json.RawMessage `db:"details"`
	Note         string          `db:"note"`
	CreatedAt    time.Time       `db:"created_at"`
}

type EventType string

const (
	EventStatement    EventType = "statement"
	EventStatusChange EventType = "status_change"
	EventDispatch     EventType = "dispatch"
	EventAssignment   EventType = "assignment"
)

func (t EventType) Valid() bool {
	switch t {
	case EventStatement, EventStatusChange, EventDispatch, EventAssignment:
		return true
	}

	return false
}
