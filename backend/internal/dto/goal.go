package dto

import (
	"time"

	"goals-system/backend/internal/models"
)

type CreateGoalRequest struct {
	Title       string            `json:"title" binding:"required,min=1,max=200"`
	Description string            `json:"description" binding:"max=2000"`
	Complexity  models.Complexity `json:"complexity"`
	Status      models.GoalStatus `json:"status"`
	ParentID    *uint             `json:"parent_id"`
	DueDate     *time.Time        `json:"due_date"`
}

type UpdateGoalRequest struct {
	Title       *string            `json:"title" binding:"omitempty,min=1,max=200"`
	Description *string            `json:"description" binding:"omitempty,max=2000"`
	Complexity  *models.Complexity `json:"complexity"`
	Status      *models.GoalStatus `json:"status"`
	DueDate     *time.Time         `json:"due_date"`
}

type GoalResponse struct {
	ID          uint               `json:"id"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	Complexity  models.Complexity  `json:"complexity"`
	Status      models.GoalStatus  `json:"status"`
	ParentID    *uint              `json:"parent_id"`
	DueDate     *time.Time         `json:"due_date"`
	CompletedAt *time.Time         `json:"completed_at"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	Children    []GoalResponse     `json:"children,omitempty"`
}

type StatsResponse struct {
	Total              int64                    `json:"total"`
	Completed          int64                    `json:"completed"`
	InProgress         int64                    `json:"in_progress"`
	CompletionRate     float64                  `json:"completion_rate"`
	ByComplexity       map[string]int64         `json:"by_complexity"`
	RecentlyCompleted  []GoalResponse           `json:"recently_completed"`
}
