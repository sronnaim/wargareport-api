package model

import (
	"time"
	"uuid"
)

type Account struct {
	ID        uuid.UUID `db:"id"`
	Email     string    `db:"email"`
	PwdHash   string    `db:"password_hash"`
	Role      string    `db:"role"`
	CreatedAt time.Time `db:"created_at"`
}

type AccRole string

const (
	RoleAdmin   AccRole = "admin"
	RoleCitizen AccRole = "citizen"
	RoleOfficer AccRole = "officer"
)

func (r AccRole) Valid() bool {
	switch r {
	case RoleAdmin, RoleCitizen, RoleOfficer:
		return true
	}

	return false
}
