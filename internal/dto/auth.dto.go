package dto

type LoginBody struct {
	Email string `json:"email" binding:"email"`
	Pwd   string `json:"password" binding:"required"`
}
