package dtos

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email" validate:"maxlength=128"`
	Password string `json:"password" binding:"required" validate:"minlength=8,maxlength=64"`
}
