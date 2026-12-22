package model

type Admin struct {
	Account
	FullName string `db:"full_name"`
}
