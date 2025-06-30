package main

import (
	"fmt"

	"github.com/victor-0x29a/school/config"
	"github.com/victor-0x29a/school/database"
)

func main() {
	config.Init()
	conn, err := database.Connect()

	if err != nil {
		panic(err)
	}

	err = conn.Ping()

	if err != nil {
		panic(err)
	} else {
		fmt.Printf("\nConnection openned\n")
	}
}
