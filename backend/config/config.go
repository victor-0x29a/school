package config

import (
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type SchoolConfig struct {
	API_PORT            int
	APP_JWT_SECRET      string
	DATABASE_PORT       string
	DATABASE_USER       string
	DATABASE_HOST       string
	DATABASE_PASSWORD   string
	DATABASE_NAME       string
	IS_TEST_ENVIRONMENT bool
	OPENAI_SECRET       string
}

var Config = SchoolConfig{}

func Init() {
	viper.AutomaticEnv()

	isTestEnvironment := viper.GetString("ENVIRONMENT") == "TEST"

	if isTestEnvironment {
		err := godotenv.Load("../.env")
		if err != nil {
			panic(err)
		}
	} else {
		err := godotenv.Load(".env")
		if err != nil {
			panic(err)
		}
	}

	viper.AutomaticEnv()

	Config.API_PORT = viper.GetInt("API_PORT")
	Config.DATABASE_HOST = viper.GetString("DATABASE_HOST")
	Config.DATABASE_PASSWORD = viper.GetString("DATABASE_PASSWORD")
	if isTestEnvironment {
		Config.DATABASE_PORT = viper.GetString("TEST_DATABASE_PORT")
	} else {
		Config.DATABASE_PORT = viper.GetString("DATABASE_PORT")
	}
	Config.DATABASE_NAME = viper.GetString("DATABASE_NAME")
	Config.DATABASE_USER = viper.GetString("DATABASE_USER")
	Config.APP_JWT_SECRET = viper.GetString("APP_JWT_SECRET")
	Config.IS_TEST_ENVIRONMENT = isTestEnvironment
	Config.OPENAI_SECRET = viper.GetString("OPENAI_SECRET")

}
