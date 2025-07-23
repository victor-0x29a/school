package testutils

import "github.com/victor-0x29a/school/database"

func ClearDatabase() {
	conn, err := database.Connect()

	if err != nil {
		panic(err)
	}

	conn.Exec("TRUNCATE TABLE user_test_history CASCADE")
	conn.Exec("TRUNCATE TABLE tests CASCADE")
	conn.Exec("TRUNCATE TABLE quests CASCADE")
	conn.Exec("TRUNCATE TABLE history_tests CASCADE")
	conn.Exec("TRUNCATE TABLE school_subjects CASCADE")
	conn.Exec("TRUNCATE TABLE users CASCADE")

	defer conn.Close()
}
