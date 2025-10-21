package test

import (
	"os"
	"path/filepath"
	"testing"

	"notion-clone/internal/config"

	"github.com/stretchr/testify/assert"
)

func setupTestEnv(t *testing.T) func() {
	// Get current directory
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}

	// Change to backend directory
	backendDir := filepath.Join(originalDir, "..")
	if err := os.Chdir(backendDir); err != nil {
		t.Fatalf("Failed to change directory: %v", err)
	}

	// Return cleanup function
	return func() {
		os.Chdir(originalDir)
	}
}

func TestDatabaseConnection(t *testing.T) {
	cleanup := setupTestEnv(t)
	defer cleanup()

	// Initialize database connection
	err := config.InitDB()
	assert.NoError(t, err, "Database connection should be established without error")

	// Check if DB instance is not nil
	db := config.GetDB()
	assert.NotNil(t, db, "Database instance should not be nil")

	// Test if we can get the underlying SQL database
	sqlDB, err := db.DB()
	assert.NoError(t, err, "Should be able to get SQL database instance")

	// Test ping
	err = sqlDB.Ping()
	assert.NoError(t, err, "Should be able to ping the database")

	// Close the connection
	err = config.CloseDB()
	assert.NoError(t, err, "Should be able to close database connection")
}

func TestLoadConfig(t *testing.T) {
	cleanup := setupTestEnv(t)
	defer cleanup()

	// Reset AppConfig before test
	config.AppConfig = nil

	// Load configuration
	cfg, err := config.LoadConfig()
	assert.NoError(t, err, "Configuration should load without error")
	assert.NotNil(t, cfg, "Configuration should not be nil")

	// Check database config values
	assert.NotEmpty(t, cfg.Database.Host, "Database host should not be empty")
	assert.NotEmpty(t, cfg.Database.Port, "Database port should not be empty")
	assert.NotEmpty(t, cfg.Database.User, "Database user should not be empty")
	assert.NotEmpty(t, cfg.Database.DBName, "Database name should not be empty")

	// Check DSN generation
	dsn := cfg.Database.GetDSN()
	assert.NotEmpty(t, dsn, "DSN should not be empty")
	assert.Contains(t, dsn, cfg.Database.Host, "DSN should contain host")
	assert.Contains(t, dsn, cfg.Database.DBName, "DSN should contain database name")
}
