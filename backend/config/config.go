package config

import (
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type SchoolConfig struct {
	API_PORT          int
	DATABASE_PORT     string
	DATABASE_USER     string
	DATABASE_HOST     string
	DATABASE_PASSWORD string
	DATABASE_TABLE    string
}

var Config = SchoolConfig{}

func Init() {
	err := godotenv.Load(".env")

	if err != nil {
		panic(err)
	}

	viper.AutomaticEnv()

	Config.API_PORT = viper.GetInt("API_PORT")
	Config.DATABASE_HOST = viper.GetString("DATABASE_HOST")
	Config.DATABASE_PASSWORD = viper.GetString("DATABASE_PASSWORD")
	if viper.GetString("ENVIRONMENT") == "TEST" {
		Config.DATABASE_PORT = viper.GetString("TEST_DATABASE_PORT")
	} else {
		Config.DATABASE_PORT = viper.GetString("DATABASE_PORT")
	}
	Config.DATABASE_TABLE = viper.GetString("DATABASE_TABLE")
	Config.DATABASE_USER = viper.GetString("DATABASE_USER")

}
