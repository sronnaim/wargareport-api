package dto

import "time"

type NewEvidence struct {
	Filename    string
	Description string
	Type        string
	Size        int64
	EvidenceID  string
}

type Evidence struct {
	ID          string    `json:"id"`
	Filename    string    `json:"filename"`
	Description string    `json:"description"`
	Type        string    `json:"type"`
	Size        int64     `json:"size"`
	ReportID    string    `json:"report_id"`
	CreatedAt   time.Time `json:"created_at"`
}
