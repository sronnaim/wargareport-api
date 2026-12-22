package dto

type CreateCitizenBody struct {
	CreateAccBody
	FullName string  `json:"fullName" binding:"required"`
	Phone    string  `json:"phone" binding:"required"`
	NIK      *string `json:"nik"`
}
