package unit_test

import (
	"testing"

	"goals-system/backend/internal/models"
	"goals-system/backend/internal/service"

	"github.com/stretchr/testify/assert"
)

func TestIsValidTransition_ValidTransitions(t *testing.T) {
	cases := []struct {
		from models.GoalStatus
		to   models.GoalStatus
	}{
		{models.StatusNotStarted, models.StatusInProgress},
		{models.StatusNotStarted, models.StatusArchived},
		{models.StatusInProgress, models.StatusCompleted},
		{models.StatusInProgress, models.StatusNotStarted},
		{models.StatusInProgress, models.StatusArchived},
		{models.StatusCompleted, models.StatusInProgress}, // reopen
	}

	for _, tc := range cases {
		assert.True(t, service.IsValidTransition(tc.from, tc.to),
			"expected valid: %s -> %s", tc.from, tc.to)
	}
}

func TestIsValidTransition_InvalidTransitions(t *testing.T) {
	cases := []struct {
		from models.GoalStatus
		to   models.GoalStatus
	}{
		// Archived is terminal
		{models.StatusArchived, models.StatusNotStarted},
		{models.StatusArchived, models.StatusInProgress},
		{models.StatusArchived, models.StatusCompleted},
		{models.StatusArchived, models.StatusArchived},
		// Completed can only reopen
		{models.StatusCompleted, models.StatusNotStarted},
		{models.StatusCompleted, models.StatusArchived},
		// Same-state "transitions"
		{models.StatusNotStarted, models.StatusNotStarted},
		{models.StatusInProgress, models.StatusInProgress},
		{models.StatusCompleted, models.StatusCompleted},
	}

	for _, tc := range cases {
		assert.False(t, service.IsValidTransition(tc.from, tc.to),
			"expected invalid: %s -> %s", tc.from, tc.to)
	}
}

func TestIsValidTransition_UnknownStatus(t *testing.T) {
	assert.False(t, service.IsValidTransition("unknown", models.StatusInProgress))
	assert.False(t, service.IsValidTransition(models.StatusNotStarted, "unknown"))
}
