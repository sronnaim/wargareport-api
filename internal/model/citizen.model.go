package model

import "time"

type Citizen struct {
	Account
	FullName  string    `db:"full_name"`
	Phone     string    `db:"phone"`
	Avatar    *string   `db:"avatar"`
	NIK       *string   `db:"nik"`
	UpdatedAt time.Time `db:"nik"`
	NotifsPref
}

type NotifsPref struct {
	PrefStatus bool `db:"status_updated"`
	PrefUrgent bool `db:"urgent_alerts"`
	PrefWeekly bool `db:"weekly_digest"`
}
