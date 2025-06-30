package database

import (
	"database/sql"
	"fmt"

	"github.com/victor-0x29a/school/config"

	_ "github.com/lib/pq"
)

func Connect() (*sql.DB, error) {
	stringConnection := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", config.Config.DATABASE_HOST, config.Config.DATABASE_PORT, config.Config.DATABASE_USER, config.Config.DATABASE_PASSWORD, config.Config.DATABASE_TABLE)

	conn, err := sql.Open("postgres", stringConnection)

	if err != nil {
		panic(err)
	}

	return conn, err
}
