package main

import (
	"fmt"
	"log"

	"goals-system/backend/internal/config"
	"goals-system/backend/internal/database"
	"goals-system/backend/internal/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}

	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("migration error: %v", err)
	}

	r := router.Setup(cfg, db)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("server starting on %s (DB: %s, env: %s)", addr, cfg.DBType, cfg.Env)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
