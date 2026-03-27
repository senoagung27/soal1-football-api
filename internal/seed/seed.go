package seed

import (
	"errors"
	"log"

	"github.com/seno/soal1-football-api/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func EnsureDefaultAdmin(db *gorm.DB, email, plainPassword string) error {
	if email == "" || plainPassword == "" {
		return errors.New("admin email/password required")
	}
	var count int64
	if err := db.Model(&models.Admin{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	admin := models.Admin{
		Email:        email,
		PasswordHash: string(hash),
	}
	if err := db.Create(&admin).Error; err != nil {
		return err
	}
	log.Printf("default admin created: %s", email)
	return nil
}
