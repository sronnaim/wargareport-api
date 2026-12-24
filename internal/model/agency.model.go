package model

import (
	"time"
	"uuid"
)

type Agency struct {
	ID             uuid.UUID `db:"id"`
	Name           string    `db:"name"`
	Jurisdiction   string    `db:"jurisdiction"`
	Phone          string    `db:"phone"`
	Email          string    `db:"email"`
	Address        string    `db:"address"`
	AvgResponseDay float32   `db:"avg_response_day"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}
