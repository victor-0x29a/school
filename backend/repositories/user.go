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

func (repo UserRepository) GetUserByEmail(email string) (*dtos.User, error) {
	query := `SELECT id, name, email, password, date_birth, role FROM users WHERE email = $1`
	row := repo.Db.QueryRow(query, email)

	user := &dtos.User{}
	err := row.Scan(&user.Id, &user.Name, &user.Email, &user.Password, &user.DateBirth, &user.Role)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return user, nil
}
