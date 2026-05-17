package main

import (
	"log"

	"github.com/shin-lang/auth-service/internal/config"
	"github.com/shin-lang/auth-service/internal/database"
	"github.com/shin-lang/auth-service/internal/router"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database connect: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		log.Fatalf("database migrate: %v", err)
	}

	r := router.New(cfg, db)
	log.Printf("auth-service listening on :%s", cfg.AppPort)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("server: %v", err)
	}
}
