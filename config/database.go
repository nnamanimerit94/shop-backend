package config

import (
	"fmt"
	"log"
	"os"

	"shopbackend/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// ConnectDatabase opens the Postgres connection using env vars and
// runs auto-migration so the tables always match the structs in models/.
func ConnectDatabase() {
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")
	sslmode := os.Getenv("DB_SSLMODE")
	if sslmode == "" {
		sslmode = "disable"
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		host, user, password, dbname, port, sslmode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatal("failed to connect to database: ", err)
	}

	err = db.AutoMigrate(
		&models.User{},
		&models.Product{},
		&models.Order{},
		&models.OrderItem{},
		&models.CreditLedger{},
		&models.Settings{},
	)
	if err != nil {
		log.Fatal("failed to migrate database: ", err)
	}

	// Ensure exactly one settings row exists so the owner always has
	// something to edit and buyers always have something to read.
	var count int64
	db.Model(&models.Settings{}).Count(&count)
	if count == 0 {
		db.Create(&models.Settings{
			BankName:      "Set your bank name",
			AccountNumber: "Set your account number",
			AccountName:   "Set your account name",
		})
	}

	DB = db
	log.Println("database connected and migrated")
}
