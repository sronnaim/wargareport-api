package model

import (
	"time"
	"uuid"
)

type Evidence struct {
	ID          uuid.UUID    `db:"id"`
	Filename    string       `db:"filename"`
	Description string       `db:"description"`
	Type        EvidenceType `db:"type"`
	Size        uint32       `db:"size"`
	URL         string       `db:"url"`
	ReportID    string       `db:"report_id"`
	CreatedAt   time.Time    `db:"created_at"`
}

type EvidenceType string

const (
	EvidenceImage EvidenceType = "image"
	EvidenceVideo EvidenceType = "video"
	EvidenceAudio EvidenceType = "audio"
)

func (e EvidenceType) Valid() bool {
	switch e {
	case EvidenceImage, EvidenceVideo, EvidenceAudio:
		return true
	}

	return false
}
