package postgres

import (
	"fmt"
	"log"
	"os"

	"github.com/kimimarokaguya/lightkid-api/src/entity"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDB() {
	// Use URL format for better pgx compatibility
	password := os.Getenv("DB_PASSWORD")
	var dsn string
	if password == "" {
		dsn = fmt.Sprintf(
			"postgres://%s@%s:%s/%s?sslmode=disable&TimeZone=Asia/Bangkok",
			os.Getenv("DB_USER"),
			os.Getenv("DB_HOST"),
			os.Getenv("DB_PORT"),
			os.Getenv("DB_NAME"),
		)
	} else {
		dsn = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=disable&TimeZone=Asia/Bangkok",
			os.Getenv("DB_USER"),
			password,
			os.Getenv("DB_HOST"),
			os.Getenv("DB_PORT"),
			os.Getenv("DB_NAME"),
		)
	}
	log.Printf("DEBUG DSN: %s", dsn)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatal("Failed to connect to postgres. \n", err)
	}

	log.Println("Connected to database")
	DB.Logger = logger.Default.LogMode(logger.Info)

	log.Println("Running Migrations")
	DB.AutoMigrate(&entity.User{}, &entity.Child{}, &entity.Tracker{}, &entity.Log{}, &entity.Milestone{}, &entity.UserMilestone{}, &entity.GrowthStandard{})
}
