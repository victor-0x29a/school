package services

import (
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/victor-0x29a/school/config"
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

func (service UserService) Login(requestParams dtos.LoginRequest) (*dtos.User, string, error) {
	user, err := service.Repository.GetUserByEmail(requestParams.Email)

	if err != nil {
		log.Println("Error fetching user by email:", err)
		return nil, "", err
	}

	if user == nil {
		return nil, "", nil
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(requestParams.Password))

	if err != nil {
		log.Printf("Password mismatch for user %s: %v", user.Email, err)
		return nil, "", err
	}

	var key []byte = []byte(config.Config.APP_JWT_SECRET)

	claims := jwt.MapClaims{
		"sub":  user.Id,
		"exp":  time.Now().Add(time.Hour * 2).Unix(),
		"role": user.Role,
	}

	var token *jwt.Token = jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	stringifiedToken, err := token.SignedString(key)

	if err != nil {
		log.Fatalf("Failed to sign token: %v", err)
		return nil, "", err
	}

	return user, stringifiedToken, nil
}
