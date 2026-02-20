package integration_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// loginAndGetToken is a helper that registers + logs in and returns the access token.
func loginAndGetToken(t *testing.T, srv *testServer, email, password string) string {
	t.Helper()
	srv.do("POST", "/api/v1/auth/register", map[string]interface{}{
		"email":    email,
		"password": password,
	}, nil)
	w := srv.do("POST", "/api/v1/auth/login", map[string]interface{}{
		"email":    email,
		"password": password,
	}, nil)
	require.Equal(t, http.StatusOK, w.Code)
	body := decodeJSON(t, w)
	return body["data"].(map[string]interface{})["access_token"].(string)
}

func TestCreateGoal_Success(t *testing.T) {
	srv := newTestServer(t)
	token := loginAndGetToken(t, srv, "goals@example.com", "Password123!")

	w := srv.do("POST", "/api/v1/goals", map[string]interface{}{
		"title":      "Learn Go",
		"complexity": "hard",
	}, srv.bearer(token))

	assert.Equal(t, http.StatusCreated, w.Code)
	body := decodeJSON(t, w)
	goal := body["data"].(map[string]interface{})["goal"].(map[string]interface{})
	assert.Equal(t, "Learn Go", goal["title"])
	assert.Equal(t, "hard", goal["complexity"])
}

func TestCreateGoal_Unauthenticated(t *testing.T) {
	srv := newTestServer(t)
	w := srv.do("POST", "/api/v1/goals", map[string]interface{}{
		"title": "Goal",
	}, nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestCreateGoal_ValidationError(t *testing.T) {
	srv := newTestServer(t)
	token := loginAndGetToken(t, srv, "valid@example.com", "Password123!")

	// Title is required
	w := srv.do("POST", "/api/v1/goals", map[string]interface{}{
		"complexity": "easy",
	}, srv.bearer(token))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestListGoals_OnlyOwnGoals(t *testing.T) {
	srv := newTestServer(t)
	token1 := loginAndGetToken(t, srv, "user1@example.com", "Password123!")
	token2 := loginAndGetToken(t, srv, "user2@example.com", "Password123!")

	// User 1 creates a goal
	srv.do("POST", "/api/v1/goals", map[string]interface{}{"title": "User1 Goal"}, srv.bearer(token1))

	// User 2 should see 0 goals
	w := srv.do("GET", "/api/v1/goals", nil, srv.bearer(token2))
	require.Equal(t, http.StatusOK, w.Code)
	body := decodeJSON(t, w)
	goals := body["data"].(map[string]interface{})["goals"].([]interface{})
	assert.Len(t, goals, 0)
}

func TestUpdateGoal_InvalidTransition(t *testing.T) {
	srv := newTestServer(t)
	token := loginAndGetToken(t, srv, "trans@example.com", "Password123!")

	// Create goal
	w := srv.do("POST", "/api/v1/goals", map[string]interface{}{"title": "Goal"}, srv.bearer(token))
	require.Equal(t, http.StatusCreated, w.Code)
	goalID := decodeJSON(t, w)["data"].(map[string]interface{})["goal"].(map[string]interface{})["id"]

	// Archive it
	srv.do("PATCH", "/api/v1/goals/"+idToString(goalID),
		map[string]interface{}{"status": "archived"}, srv.bearer(token))

	// ARCHIVED → IN_PROGRESS must fail
	w = srv.do("PATCH", "/api/v1/goals/"+idToString(goalID),
		map[string]interface{}{"status": "in_progress"}, srv.bearer(token))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDeleteGoal_OtherUsersGoal_Forbidden(t *testing.T) {
	srv := newTestServer(t)
	token1 := loginAndGetToken(t, srv, "owner@example.com", "Password123!")
	token2 := loginAndGetToken(t, srv, "attacker@example.com", "Password123!")

	// Token1 creates a goal
	w := srv.do("POST", "/api/v1/goals", map[string]interface{}{"title": "Secret Goal"}, srv.bearer(token1))
	require.Equal(t, http.StatusCreated, w.Code)
	goalID := decodeJSON(t, w)["data"].(map[string]interface{})["goal"].(map[string]interface{})["id"]

	// Token2 tries to delete it — must be 403 or 404
	w = srv.do("DELETE", "/api/v1/goals/"+idToString(goalID), nil, srv.bearer(token2))
	assert.True(t, w.Code == http.StatusForbidden || w.Code == http.StatusNotFound)
}

func TestGetStats(t *testing.T) {
	srv := newTestServer(t)
	token := loginAndGetToken(t, srv, "stats@example.com", "Password123!")

	// Create a few goals
	srv.do("POST", "/api/v1/goals", map[string]interface{}{"title": "G1", "complexity": "easy"}, srv.bearer(token))
	srv.do("POST", "/api/v1/goals", map[string]interface{}{"title": "G2", "complexity": "hard"}, srv.bearer(token))

	w := srv.do("GET", "/api/v1/goals/stats", nil, srv.bearer(token))
	require.Equal(t, http.StatusOK, w.Code)
	body := decodeJSON(t, w)
	data := body["data"].(map[string]interface{})
	assert.Equal(t, float64(2), data["total"])
}

func idToString(id interface{}) string {
	switch v := id.(type) {
	case float64:
		return fmt.Sprintf("%.0f", v)
	case string:
		return v
	default:
		return "0"
	}
}
