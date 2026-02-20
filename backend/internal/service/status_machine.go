package service

import "goals-system/backend/internal/models"

// ValidTransitions defines all allowed status changes.
// ARCHIVED is a terminal state — no outgoing transitions.
var ValidTransitions = map[models.GoalStatus][]models.GoalStatus{
	models.StatusNotStarted: {models.StatusInProgress, models.StatusArchived},
	models.StatusInProgress: {models.StatusCompleted, models.StatusNotStarted, models.StatusArchived},
	models.StatusCompleted:  {models.StatusInProgress}, // reopen
	models.StatusArchived:   {},                         // terminal
}

func IsValidTransition(from, to models.GoalStatus) bool {
	allowed, exists := ValidTransitions[from]
	if !exists {
		return false
	}
	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}
