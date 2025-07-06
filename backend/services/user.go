package services

import (
	"github.com/victor-0x29a/school/dtos"
	"github.com/victor-0x29a/school/repositories"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	Repository repositories.UserRepository
}

func (service UserService) CreateUser(userData *dtos.User) (string, error) {
	passwordBytes, err := bcrypt.GenerateFromPassword([]byte(userData.Password), bcrypt.DefaultCost)

	if err != nil {
		return "", err
	}

	userData.Password = string(passwordBytes)
	userData.Role = "student" // Default role for new users
	userData.DateBirth = userData.DateBirth.UTC()

	generatedId, err := service.Repository.CreateUser(userData)

	if err != nil {
		return "", err
	}

	return generatedId, nil
}
