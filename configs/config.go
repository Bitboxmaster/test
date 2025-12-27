package configs

import (
	"log"
	"os"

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
	// envFile := os.Getenv("ENV_FILE")
	// wd, _ := os.Getwd()
	// log.Println("WD:", wd)

	// if err := godotenv.Load(envFile); err != nil {
	// 	log.Println("Error loading .env, using default")
	// }

	// if os.Getenv("TOKEN") == "" {
	// 	log.Println("TOKEN is empty, check env path")
	// }
	// return &Config{
	// 	Db:   DbConfig{Dsn: os.Getenv("DSN")},
	// 	Auth: AuthConfig{Secret: os.Getenv("TOKEN")},
	// }
	wd, errWd := os.Getwd()
	if errWd == nil {
		log.Println("WD:", wd)
	}
	envFile := os.Getenv("ENV_FILE")

	candidates := []string{}
	if envFile != "" {
		candidates = append(candidates, envFile)
	} else {
		candidates = append(candidates, ".env", "../.env")
	}
	loaded := false
	var lastErr error
	for _, path := range candidates {
		if err := godotenv.Load(path); err == nil {
			log.Println("Loaded env file:", path)
			loaded = true
			break
		} else {
			lastErr = err
		}
	}
	if !loaded {
		if envFile != "" {
			log.Println("Error loading ENV_FILE (", envFile, ") using default:", lastErr)
		} else {
			log.Println("Error loading .env (tried .env and ../.env), using default:", lastErr)
		}
	}
	if os.Getenv("TOKEN") == "" {
		log.Println("TOKEN is empty, check env path")
	}
	return &Config{
		Db:   DbConfig{Dsn: os.Getenv("DSN")},
		Auth: AuthConfig{Secret: os.Getenv("TOKEN")},
	}
}
