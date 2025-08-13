package repositories

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/victor-0x29a/school/dtos"
)

type TestRepository struct {
	Db *sql.DB
}

func (repo TestRepository) CreateTest(questData *dtos.Test) (string, error) {
	generatedId := uuid.New().String()

	query := `INSERT INTO tests (id, title, quests, school_subject, created_at, school_year) VALUES ($1, $2, $3, $4, $5, $6, &7)`

	_, err := repo.Db.Exec(
		query,
		generatedId,
		questData.Title,
		questData.Quests,
		questData.SchoolSubject,
		questData.CreatedAt,
		questData.SchoolYear,
	)

	if err != nil {
		return "", err
	}

	return generatedId, nil
}
