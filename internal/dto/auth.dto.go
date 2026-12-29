package dto

type LoginBody struct {
	Email string `json:"email" binding:"email"`
	Pwd   string `json:"password" binding:"required"`
}

type UpdatePasswordBody struct {
	PwdOld string `json:"oldPassword" binding:"required"`
	PwdNew string `json:"newPassword" binding:"required,min=8"`
}
