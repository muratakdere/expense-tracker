package database

import (
	"github.com/muratakdere/expense-tracker/models"

	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Transaction{},
		&models.RefreshToken{},
	)
}
