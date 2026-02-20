package service

import (
	"fmt"
	"time"

	"goals-system/backend/internal/dto"
	"goals-system/backend/internal/models"
	"goals-system/backend/internal/repository"

	"gorm.io/gorm"
)

type GoalService struct {
	goalRepo *repository.GoalRepository
	db       *gorm.DB
}

func NewGoalService(goalRepo *repository.GoalRepository, db *gorm.DB) *GoalService {
	return &GoalService{goalRepo: goalRepo, db: db}
}

func (s *GoalService) ListGoals(userID uint, status, complexity string) ([]models.Goal, error) {
	return s.goalRepo.FindRootsByUser(userID, status, complexity)
}

func (s *GoalService) GetGoal(id, userID uint) (*models.Goal, error) {
	goal, err := s.goalRepo.FindByID(id)
	if err != nil {
		return nil, ErrGoalNotFound
	}
	if goal.UserID != userID {
		return nil, ErrForbidden
	}
	return goal, nil
}

func (s *GoalService) CreateGoal(userID uint, req dto.CreateGoalRequest) (*models.Goal, error) {
	// Validate complexity
	if req.Complexity == "" {
		req.Complexity = models.ComplexityMedium
	}
	if !isValidComplexity(req.Complexity) {
		return nil, fmt.Errorf("invalid complexity value")
	}

	// Validate status
	if req.Status == "" {
		req.Status = models.StatusNotStarted
	}
	if !isValidStatus(req.Status) {
		return nil, fmt.Errorf("invalid status value")
	}

	// Verify parent belongs to same user
	if req.ParentID != nil {
		parent, err := s.goalRepo.FindByIDRaw(*req.ParentID)
		if err != nil {
			return nil, ErrGoalNotFound
		}
		if parent.UserID != userID {
			return nil, ErrForbidden
		}
	}

	goal := &models.Goal{
		Title:       req.Title,
		Description: req.Description,
		Complexity:  req.Complexity,
		Status:      req.Status,
		ParentID:    req.ParentID,
		DueDate:     req.DueDate,
		UserID:      userID,
	}
	if err := s.goalRepo.Create(goal); err != nil {
		return nil, fmt.Errorf("create goal: %w", err)
	}
	return goal, nil
}

func (s *GoalService) UpdateGoal(id, userID uint, req dto.UpdateGoalRequest) (*models.Goal, error) {
	goal, err := s.goalRepo.FindByIDRaw(id)
	if err != nil {
		return nil, ErrGoalNotFound
	}
	if goal.UserID != userID {
		return nil, ErrForbidden
	}

	if req.Title != nil {
		goal.Title = *req.Title
	}
	if req.Description != nil {
		goal.Description = *req.Description
	}
	if req.Complexity != nil {
		if !isValidComplexity(*req.Complexity) {
			return nil, fmt.Errorf("invalid complexity value")
		}
		goal.Complexity = *req.Complexity
	}
	if req.DueDate != nil {
		goal.DueDate = req.DueDate
	}

	// Status change: validate transition, run propagation in transaction
	if req.Status != nil && *req.Status != goal.Status {
		if !IsValidTransition(goal.Status, *req.Status) {
			return nil, ErrInvalidStatusTransition
		}

		txErr := s.db.Transaction(func(tx *gorm.DB) error {
			now := time.Now()
			goal.Status = *req.Status
			if *req.Status == models.StatusCompleted {
				goal.CompletedAt = &now
			} else {
				goal.CompletedAt = nil
			}
			if err := tx.Save(goal).Error; err != nil {
				return err
			}
			if *req.Status == models.StatusCompleted && goal.ParentID != nil {
				return s.propagateCompletion(tx, *goal.ParentID)
			}
			return nil
		})
		if txErr != nil {
			return nil, fmt.Errorf("update goal: %w", txErr)
		}
		return goal, nil
	}

	if err := s.goalRepo.Update(goal); err != nil {
		return nil, fmt.Errorf("update goal: %w", err)
	}
	return goal, nil
}

func (s *GoalService) DeleteGoal(id, userID uint) error {
	goal, err := s.goalRepo.FindByIDRaw(id)
	if err != nil {
		return ErrGoalNotFound
	}
	if goal.UserID != userID {
		return ErrForbidden
	}
	return s.goalRepo.Delete(id)
}

func (s *GoalService) GetStats(userID uint) (*dto.StatsResponse, error) {
	total, completed, inProgress, byCplx, recentlyCompleted, err := s.goalRepo.GetStats(userID)
	if err != nil {
		return nil, fmt.Errorf("get stats: %w", err)
	}

	byComplexity := make(map[string]int64)
	for _, c := range byCplx {
		byComplexity[c.Complexity] = c.Count
	}

	var completionRate float64
	if total > 0 {
		completionRate = float64(completed) / float64(total) * 100
	}

	recentResponses := make([]dto.GoalResponse, len(recentlyCompleted))
	for i, g := range recentlyCompleted {
		recentResponses[i] = goalToResponse(g)
	}

	return &dto.StatsResponse{
		Total:             total,
		Completed:         completed,
		InProgress:        inProgress,
		CompletionRate:    completionRate,
		ByComplexity:      byComplexity,
		RecentlyCompleted: recentResponses,
	}, nil
}

// propagateCompletion checks if all siblings of parentID are completed;
// if so, marks the parent as completed and recurses upward.
// Must be called within a transaction.
func (s *GoalService) propagateCompletion(tx *gorm.DB, parentID uint) error {
	siblings, err := s.goalRepo.FindSiblings(tx, parentID)
	if err != nil {
		return err
	}

	for _, sibling := range siblings {
		if sibling.Status != models.StatusCompleted {
			return nil // not all done yet
		}
	}

	// All siblings completed — mark parent as completed
	var parent models.Goal
	if err := tx.First(&parent, parentID).Error; err != nil {
		return err
	}

	// Only propagate if parent isn't already completed or archived
	if parent.Status == models.StatusCompleted || parent.Status == models.StatusArchived {
		return nil
	}

	now := time.Now()
	parent.Status = models.StatusCompleted
	parent.CompletedAt = &now
	if err := tx.Save(&parent).Error; err != nil {
		return err
	}

	if parent.ParentID != nil {
		return s.propagateCompletion(tx, *parent.ParentID)
	}
	return nil
}

func goalToResponse(g models.Goal) dto.GoalResponse {
	resp := dto.GoalResponse{
		ID:          g.ID,
		Title:       g.Title,
		Description: g.Description,
		Complexity:  g.Complexity,
		Status:      g.Status,
		ParentID:    g.ParentID,
		DueDate:     g.DueDate,
		CompletedAt: g.CompletedAt,
		CreatedAt:   g.CreatedAt,
		UpdatedAt:   g.UpdatedAt,
	}
	for _, child := range g.Children {
		resp.Children = append(resp.Children, goalToResponse(child))
	}
	return resp
}

func isValidComplexity(c models.Complexity) bool {
	switch c {
	case models.ComplexityEasy, models.ComplexityMedium, models.ComplexityHard, models.ComplexityEpic:
		return true
	}
	return false
}

func isValidStatus(s models.GoalStatus) bool {
	switch s {
	case models.StatusNotStarted, models.StatusInProgress, models.StatusCompleted, models.StatusArchived:
		return true
	}
	return false
}
