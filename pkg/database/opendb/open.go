package opendb

import (
	bank "credit-card-validator/internal/Bank"
	"credit-card-validator/pkg/database/config"
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init() error {
	cfg := config.Load()

	connStr := cfg.GetConnectionString()

	config := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	var err error
	DB, err = gorm.Open(postgres.Open(connStr), config)
	if err != nil {
		return fmt.Errorf("Failed to connectiom to database: %v", err)
	}

	log.Println("Succsesfully to connection to database")

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	err = DB.AutoMigrate(&bank.Bank{})
	if err != nil {
		return fmt.Errorf("Failed AutoMigrate: %v", err)
	}

	log.Println("Database migrated successfuly")
	return nil
}