package configs

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Db   DbConfig
	Auth AuthConfig
}
type DbConfig struct {
	Dsn string
}
type AuthConfig struct {
	Secret string
}

func LoadConfig() *Config {
	wd, _ := os.Getwd()
	log.Println("WD:", wd)
	envFile := os.Getenv("ENV_FILE")
	if envFile == "" {
		if strings.HasSuffix(wd, "/cmd") {
			envFile = "../.env"
		} else {
			envFile = ".env"
		}
	}
	if err := godotenv.Load(envFile); err != nil {
		log.Printf("Error loading %s, using default: %v\n", envFile, err)
	} else {
		log.Println("Loaded env file:", envFile)
	}
	dsn := os.Getenv("DSN")
	token := os.Getenv("TOKEN")
	if token == "" {
		log.Println("TOKEN is empty, check env path")
	}

	return &Config{
		Db:   DbConfig{Dsn: dsn},
		Auth: AuthConfig{Secret: token},
	}
}
