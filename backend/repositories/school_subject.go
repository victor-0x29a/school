package repositories

import (
	"database/sql"

	"github.com/victor-0x29a/school/dtos"
)

type SchoolSubjectRepository struct {
	Db *sql.DB
}

func (repository SchoolSubjectRepository) CreateSchoolSubject(requestData dtos.CreateSchoolSubjectRequest) (int64, error) {
	var id int64
	query := `INSERT INTO school_subjects (name) VALUES ($1) RETURNING id`
	err := repository.Db.QueryRow(query, requestData.Name).Scan(&id)

	if err != nil {
		return 0, err
	}

	return id, nil
}

func (repository SchoolSubjectRepository) GetSchoolSubjectById(id int64) (*dtos.SchoolSubject, error) {
	query := `SELECT id, name FROM school_subjects WHERE id = $1`
	row := repository.Db.QueryRow(query, id)

	schoolSubject := &dtos.SchoolSubject{}
	err := row.Scan(&schoolSubject.Id, &schoolSubject.Name)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return schoolSubject, nil
}
