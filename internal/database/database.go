package database

import (
	"log"
	"os"
	"path/filepath"

	"github.com/seno/soal1-football-api/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Open(path string) (*gorm.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil && !os.IsExist(err) {
		return nil, err
	}

	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&models.Admin{},
		&models.Team{},
		&models.Player{},
		&models.Match{},
		&models.MatchResult{},
		&models.Goal{},
	); err != nil {
		return nil, err
	}

	// Partial unique index: nomor punggung unik per tim untuk baris aktif (bukan soft-deleted)
	if err := db.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_players_team_jersey_active
		ON players (team_id, jersey_number)
		WHERE deleted_at IS NULL;
	`).Error; err != nil {
		log.Printf("partial index players: %v", err)
	}

	return db, nil
}
