package models

import (
	"time"

	"gorm.io/gorm"
)

type Complexity string
type GoalStatus string

const (
	ComplexityEasy   Complexity = "easy"
	ComplexityMedium Complexity = "medium"
	ComplexityHard   Complexity = "hard"
	ComplexityEpic   Complexity = "epic"
)

const (
	StatusNotStarted GoalStatus = "not_started"
	StatusInProgress GoalStatus = "in_progress"
	StatusCompleted  GoalStatus = "completed"
	StatusArchived   GoalStatus = "archived"
)

type Goal struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	Title       string         `gorm:"not null;size:200" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	Complexity  Complexity     `gorm:"type:varchar(10);not null;default:'medium'" json:"complexity"`
	Status      GoalStatus     `gorm:"type:varchar(15);not null;default:'not_started'" json:"status"`
	DueDate     *time.Time     `json:"due_date"`
	CompletedAt *time.Time     `json:"completed_at"`

	UserID uint  `gorm:"not null;index" json:"user_id"`
	User   User  `gorm:"foreignKey:UserID" json:"-"`

	// Adjacency list self-reference
	ParentID *uint  `gorm:"index" json:"parent_id"`
	Parent   *Goal  `gorm:"foreignKey:ParentID" json:"-"`
	Children []Goal `gorm:"foreignKey:ParentID" json:"children,omitempty"`

	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
