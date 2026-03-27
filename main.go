package main

import (
	"log"

	"github.com/seno/soal1-football-api/internal/config"
	"github.com/seno/soal1-football-api/internal/database"
	"github.com/seno/soal1-football-api/internal/routes"
	"github.com/seno/soal1-football-api/internal/seed"
)

func main() {
	cfg := config.Load()
	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET must be at least 32 characters (set env JWT_SECRET)")
	}

	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	if err := seed.EnsureDefaultAdmin(db, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		log.Fatalf("seed admin: %v", err)
	}

	r := routes.Register(db, cfg)
	addr := ":" + cfg.Port
	log.Printf("listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
