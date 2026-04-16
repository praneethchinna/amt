package database

import (
	"auth-service/internal/config"
	"auth-service/internal/models"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable", cfg.Host, cfg.Dbuser, cfg.Dbpassword, cfg.Dbname, cfg.Dbport)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err := db.AutoMigrate(&models.User{}); err != nil {
		log.Fatal("Failed to migrate database")
	}

	if err != nil {
		log.Fatal("Failed to connect to database")
	}

	return db
}
