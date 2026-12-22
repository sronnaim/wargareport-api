package model

type Citizen struct {
	Account
	FullName  string  `db:"full_name"`
	Phone     string  `db:"phone"`
	Avatar    *string `db:"avatar"`
	NIK       *string `db:"nik"`
	UpdatedAt string  `db:"nik"`
}
