package dtos

import (
	"time"
)

type User struct {
	Id        string    `json:"id"`
	Name      string    `json:"name" binding:"required" validate:"minlength=5,maxlength=25"`
	Email     string    `json:"email" binding:"required,email" validate:"maxlength=128"`
	Password  string    `json:"password" binding:"required" validate:"minlength=8,maxlength=64"`
	DateBirth time.Time `json:"date_birth" binding:"required" validate:"minyear=18"`
	Role      string    `json:"role" binding:"required,oneof=admin student"`
}
