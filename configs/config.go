package configs

import (
	"fmt"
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

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=5432 sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("PG_PASSWORD"),
		os.Getenv("DB_NAME"),
	)
	secret := os.Getenv("SECRET")
	if secret == "" {
		log.Println("SECRET is empty, check env path")
	}

	return &Config{
		Db:   DbConfig{Dsn: dsn},
		Auth: AuthConfig{Secret: secret},
	}
}
