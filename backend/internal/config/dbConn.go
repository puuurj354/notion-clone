package config

import (
	"fmt"
	"log"
	"notion-clone/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB is the global database connection instance
var DB *gorm.DB

// InitDB initializes the database connection
func InitDB() error {
	// Load configuration first
	cfg, err := LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Get database connection string
	dsn := cfg.Database.GetDSN()

	// Connect to database
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	err = database.AutoMigrate(
        &models.User{},
        &models.Workspace{},
        &models.WorkspaceMember{},
        &models.Page{},
        &models.PageCollaborator{},
    )
    if err != nil {
        log.Fatalf("❌ Gagal migrasi database: %v", err)
    }

    log.Println("✅ Migrasi database sukses")

	// Get underlying sql.DB to configure connection pool
	sqlDB, err := database.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	// Test the connection
	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	DB = database
	log.Println("Database connection established successfully")
	return nil
}

// CloseDB closes the database connection
func CloseDB() error {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			return fmt.Errorf("failed to get database instance: %w", err)
		}
		if err := sqlDB.Close(); err != nil {
			return fmt.Errorf("failed to close database: %w", err)
		}
		log.Println("Database connection closed")
	}
	return nil
}

// GetDB returns the database connection instance
func GetDB() *gorm.DB {
	return DB
}
