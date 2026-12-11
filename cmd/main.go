package main

import (
	"context"
	"log"

	"github.com/ratul0407/hiredev-go/internal/application/http"
	"github.com/ratul0407/hiredev-go/internal/infra/config"
	"github.com/ratul0407/hiredev-go/internal/infra/db/postgres"
)

func main() {
	ctx := context.Background()
	cfg := config.LoadConfig()

	pool, err := postgres.NewPostgresDB(ctx, cfg.DbUrl)
	if err != nil {
		log.Fatal("Could not connect to db")
	}
	defer pool.Close()
	http.Server(cfg.Port)
}
