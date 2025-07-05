package repositories

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/victor-0x29a/school/dtos"
)

type UserRepository struct {
	Db *sql.DB
}

func (repo UserRepository) CreateUser(userData *dtos.User) (string, error) {
	generatedId := uuid.New().String()
	query := `INSERT INTO users (id, name, email, password, date_birth, role) VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := repo.Db.Exec(query, generatedId, userData.Name, userData.Email, userData.Password, userData.DateBirth, userData.Role)

	if err != nil {
		return "", err
	}

	return generatedId, nil
}
