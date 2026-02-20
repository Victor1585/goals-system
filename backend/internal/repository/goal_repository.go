package repository

import (
	"goals-system/backend/internal/models"

	"gorm.io/gorm"
)

type GoalRepository struct {
	db *gorm.DB
}

func NewGoalRepository(db *gorm.DB) *GoalRepository {
	return &GoalRepository{db: db}
}

// FindRootsByUser returns top-level goals with 3 levels of children preloaded.
func (r *GoalRepository) FindRootsByUser(userID uint, status, complexity string) ([]models.Goal, error) {
	q := r.db.Where("user_id = ? AND parent_id IS NULL", userID).
		Preload("Children.Children.Children")

	if status != "" {
		q = q.Where("status = ?", status)
	}
	if complexity != "" {
		q = q.Where("complexity = ?", complexity)
	}

	var goals []models.Goal
	if err := q.Order("created_at DESC").Find(&goals).Error; err != nil {
		return nil, err
	}
	return goals, nil
}

// FindByID returns a goal with its children preloaded.
func (r *GoalRepository) FindByID(id uint) (*models.Goal, error) {
	var goal models.Goal
	if err := r.db.Preload("Children.Children.Children").First(&goal, id).Error; err != nil {
		return nil, err
	}
	return &goal, nil
}

// FindByIDRaw returns a goal without preloading children.
func (r *GoalRepository) FindByIDRaw(id uint) (*models.Goal, error) {
	var goal models.Goal
	if err := r.db.First(&goal, id).Error; err != nil {
		return nil, err
	}
	return &goal, nil
}

func (r *GoalRepository) Create(goal *models.Goal) error {
	return r.db.Create(goal).Error
}

func (r *GoalRepository) Update(goal *models.Goal) error {
	return r.db.Save(goal).Error
}

func (r *GoalRepository) Delete(id uint) error {
	return r.db.Delete(&models.Goal{}, id).Error
}

// FindSiblings returns all goals with the same parent (including the goal itself).
func (r *GoalRepository) FindSiblings(tx *gorm.DB, parentID uint) ([]models.Goal, error) {
	var goals []models.Goal
	if err := tx.Where("parent_id = ?", parentID).Find(&goals).Error; err != nil {
		return nil, err
	}
	return goals, nil
}

type ComplexityCount struct {
	Complexity string
	Count      int64
}

func (r *GoalRepository) GetStats(userID uint) (total, completed, inProgress int64, byComplexity []ComplexityCount, recentlyCompleted []models.Goal, err error) {
	r.db.Model(&models.Goal{}).Where("user_id = ?", userID).Count(&total)
	r.db.Model(&models.Goal{}).Where("user_id = ? AND status = ?", userID, models.StatusCompleted).Count(&completed)
	r.db.Model(&models.Goal{}).Where("user_id = ? AND status = ?", userID, models.StatusInProgress).Count(&inProgress)

	r.db.Model(&models.Goal{}).
		Select("complexity, count(*) as count").
		Where("user_id = ?", userID).
		Group("complexity").
		Scan(&byComplexity)

	r.db.Where("user_id = ? AND status = ?", userID, models.StatusCompleted).
		Order("completed_at DESC").
		Limit(5).
		Find(&recentlyCompleted)

	return
}
