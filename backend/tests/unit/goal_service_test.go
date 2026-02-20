package unit_test

import (
	"testing"

	"goals-system/backend/internal/dto"
	"goals-system/backend/internal/models"
	"goals-system/backend/internal/repository"
	"goals-system/backend/internal/service"
	"goals-system/backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPropagateCompletion_AllChildrenComplete(t *testing.T) {
	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "test@example.com")

	parent := testutil.CreateGoal(t, db, user.ID, "Parent Goal", nil)
	child1 := testutil.CreateGoal(t, db, user.ID, "Child 1", &parent.ID)
	child2 := testutil.CreateGoal(t, db, user.ID, "Child 2", &parent.ID)

	goalRepo := repository.NewGoalRepository(db)
	goalSvc := service.NewGoalService(goalRepo, db)

	// Transition children: NOT_STARTED → IN_PROGRESS → COMPLETED
	inProgress := models.StatusInProgress
	completed := models.StatusCompleted

	_, err := goalSvc.UpdateGoal(child1.ID, user.ID, statusUpdate(&inProgress))
	require.NoError(t, err)
	_, err = goalSvc.UpdateGoal(child1.ID, user.ID, statusUpdate(&completed))
	require.NoError(t, err)

	_, err = goalSvc.UpdateGoal(child2.ID, user.ID, statusUpdate(&inProgress))
	require.NoError(t, err)
	_, err = goalSvc.UpdateGoal(child2.ID, user.ID, statusUpdate(&completed))
	require.NoError(t, err)

	// Parent should be auto-completed
	var updatedParent models.Goal
	db.First(&updatedParent, parent.ID)
	assert.Equal(t, models.StatusCompleted, updatedParent.Status)
	assert.NotNil(t, updatedParent.CompletedAt)
}

func TestPropagateCompletion_PartialChildren_NoChange(t *testing.T) {
	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "partial@example.com")

	parent := testutil.CreateGoal(t, db, user.ID, "Parent", nil)
	child1 := testutil.CreateGoal(t, db, user.ID, "Child 1", &parent.ID)
	testutil.CreateGoal(t, db, user.ID, "Child 2", &parent.ID)

	goalRepo := repository.NewGoalRepository(db)
	goalSvc := service.NewGoalService(goalRepo, db)

	// Transition child1: NOT_STARTED → IN_PROGRESS → COMPLETED
	inProgress := models.StatusInProgress
	completed := models.StatusCompleted
	_, err := goalSvc.UpdateGoal(child1.ID, user.ID, statusUpdate(&inProgress))
	require.NoError(t, err)
	_, err = goalSvc.UpdateGoal(child1.ID, user.ID, statusUpdate(&completed))
	require.NoError(t, err)

	// Parent must NOT be completed
	var updatedParent models.Goal
	db.First(&updatedParent, parent.ID)
	assert.Equal(t, models.StatusNotStarted, updatedParent.Status)
}

func TestPropagateCompletion_ThreeLevelChain(t *testing.T) {
	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "chain@example.com")

	grandparent := testutil.CreateGoal(t, db, user.ID, "Grandparent", nil)
	parent := testutil.CreateGoal(t, db, user.ID, "Parent", &grandparent.ID)
	child := testutil.CreateGoal(t, db, user.ID, "Child", &parent.ID)

	goalRepo := repository.NewGoalRepository(db)
	goalSvc := service.NewGoalService(goalRepo, db)

	// Transition child: NOT_STARTED → IN_PROGRESS → COMPLETED
	inProgress := models.StatusInProgress
	completed := models.StatusCompleted
	_, err := goalSvc.UpdateGoal(child.ID, user.ID, statusUpdate(&inProgress))
	require.NoError(t, err)
	_, err = goalSvc.UpdateGoal(child.ID, user.ID, statusUpdate(&completed))
	require.NoError(t, err)

	// Both parent and grandparent should be completed
	var updatedParent, updatedGrandparent models.Goal
	db.First(&updatedParent, parent.ID)
	db.First(&updatedGrandparent, grandparent.ID)

	assert.Equal(t, models.StatusCompleted, updatedParent.Status)
	assert.Equal(t, models.StatusCompleted, updatedGrandparent.Status)
}

func TestUpdateGoal_InvalidStatusTransition(t *testing.T) {
	db := testutil.NewTestDB(t)
	user := testutil.CreateUser(t, db, "transition@example.com")
	goal := testutil.CreateGoal(t, db, user.ID, "Goal", nil)

	// Archive the goal
	db.Model(goal).Update("status", models.StatusArchived)

	goalRepo := repository.NewGoalRepository(db)
	goalSvc := service.NewGoalService(goalRepo, db)

	// Try to move from ARCHIVED to IN_PROGRESS — should fail
	inProgress := models.StatusInProgress
	_, err := goalSvc.UpdateGoal(goal.ID, user.ID, statusUpdate(&inProgress))
	assert.ErrorIs(t, err, service.ErrInvalidStatusTransition)
}

// statusUpdate is a helper to create an UpdateGoalRequest with only status set.
func statusUpdate(status *models.GoalStatus) dto.UpdateGoalRequest {
	return dto.UpdateGoalRequest{Status: status}
}
