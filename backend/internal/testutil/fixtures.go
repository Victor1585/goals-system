package testutil

import (
	"testing"

	"goals-system/backend/internal/models"

	"gorm.io/gorm"
)

func CreateUser(t *testing.T, db *gorm.DB, email string) *models.User {
	t.Helper()
	user := &models.User{
		Email:        email,
		PasswordHash: "$2a$12$testhashtesthashhash123456", // bcrypt placeholder
		Name:         "Test User",
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("create test user: %v", err)
	}
	return user
}

func CreateGoal(t *testing.T, db *gorm.DB, userID uint, title string, parentID *uint) *models.Goal {
	t.Helper()
	goal := &models.Goal{
		Title:      title,
		Complexity: models.ComplexityMedium,
		Status:     models.StatusNotStarted,
		UserID:     userID,
		ParentID:   parentID,
	}
	if err := db.Create(goal).Error; err != nil {
		t.Fatalf("create test goal: %v", err)
	}
	return goal
}
