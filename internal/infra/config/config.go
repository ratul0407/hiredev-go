package config

import (
	"errors"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DbUrl       string
	FrontendUrl string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	}
	cfg := &Config{
		Port:        os.Getenv("Port"),
		DbUrl:       os.Getenv("DATABASE_URL"),
		FrontendUrl: os.Getenv("FRONTEND_URL"),
	}
	return cfg
}
