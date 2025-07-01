package repositories

import (
	"database/sql"
	"time"
)

type CommonRepository struct {
	Db *sql.DB
}

func (repository *CommonRepository) Ping() (float64, error) {
	start := time.Now()

	err := repository.Db.Ping()

	elapsed := time.Since(start)

	return elapsed.Seconds(), err
}
