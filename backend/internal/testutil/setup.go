package testutil

import (
	"testing"

	"goals-system/backend/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewTestDB creates an in-memory SQLite database with all tables migrated.
func NewTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}

	if err := db.AutoMigrate(&models.User{}, &models.Goal{}); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}

	// Clean tables before each test
	t.Cleanup(func() {
		db.Exec("DELETE FROM goals")
		db.Exec("DELETE FROM users")
	})

	return db
}
