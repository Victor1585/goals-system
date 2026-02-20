package integration_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegister_Success(t *testing.T) {
	srv := newTestServer(t)

	w := srv.do("POST", "/api/v1/auth/register", map[string]interface{}{
		"email":    "user@example.com",
		"password": "Password123!",
		"name":     "Test User",
	}, nil)

	assert.Equal(t, http.StatusCreated, w.Code)
	body := decodeJSON(t, w)
	data := body["data"].(map[string]interface{})
	user := data["user"].(map[string]interface{})
	assert.Equal(t, "user@example.com", user["email"])
}

func TestRegister_DuplicateEmail(t *testing.T) {
	srv := newTestServer(t)

	payload := map[string]interface{}{
		"email":    "dup@example.com",
		"password": "Password123!",
	}
	srv.do("POST", "/api/v1/auth/register", payload, nil)
	w := srv.do("POST", "/api/v1/auth/register", payload, nil)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestRegister_ValidationError(t *testing.T) {
	srv := newTestServer(t)

	w := srv.do("POST", "/api/v1/auth/register", map[string]interface{}{
		"email":    "not-an-email",
		"password": "short",
	}, nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestLogin_Success(t *testing.T) {
	srv := newTestServer(t)

	srv.do("POST", "/api/v1/auth/register", map[string]interface{}{
		"email":    "login@example.com",
		"password": "Password123!",
	}, nil)

	w := srv.do("POST", "/api/v1/auth/login", map[string]interface{}{
		"email":    "login@example.com",
		"password": "Password123!",
	}, nil)

	require.Equal(t, http.StatusOK, w.Code)
	body := decodeJSON(t, w)
	data := body["data"].(map[string]interface{})
	assert.NotEmpty(t, data["access_token"])

	// Refresh token cookie must be set
	cookies := w.Result().Cookies()
	var foundRefresh bool
	for _, c := range cookies {
		if c.Name == "refresh_token" {
			foundRefresh = true
			assert.True(t, c.HttpOnly)
		}
	}
	assert.True(t, foundRefresh, "refresh_token cookie must be set")
}

func TestLogin_WrongPassword(t *testing.T) {
	srv := newTestServer(t)

	srv.do("POST", "/api/v1/auth/register", map[string]interface{}{
		"email":    "wrongpass@example.com",
		"password": "Password123!",
	}, nil)

	w := srv.do("POST", "/api/v1/auth/login", map[string]interface{}{
		"email":    "wrongpass@example.com",
		"password": "WrongPassword!",
	}, nil)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRefresh_WithValidCookie(t *testing.T) {
	srv := newTestServer(t)

	srv.do("POST", "/api/v1/auth/register", map[string]interface{}{
		"email":    "refresh@example.com",
		"password": "Password123!",
	}, nil)
	loginResp := srv.do("POST", "/api/v1/auth/login", map[string]interface{}{
		"email":    "refresh@example.com",
		"password": "Password123!",
	}, nil)
	require.Equal(t, http.StatusOK, loginResp.Code)

	// Extract refresh token cookie and replay it
	var refreshCookie string
	for _, c := range loginResp.Result().Cookies() {
		if c.Name == "refresh_token" {
			refreshCookie = c.Value
		}
	}
	require.NotEmpty(t, refreshCookie)

	req := newRequestWithCookie(t, "POST", "/api/v1/auth/refresh", nil, "refresh_token", refreshCookie)
	w := newRecorder()
	srv.engine.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := decodeJSON(t, w)
	data := body["data"].(map[string]interface{})
	assert.NotEmpty(t, data["access_token"])
}

func TestRefresh_NoCookie(t *testing.T) {
	srv := newTestServer(t)
	w := srv.do("POST", "/api/v1/auth/refresh", nil, nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestLogout(t *testing.T) {
	srv := newTestServer(t)
	w := srv.do("POST", "/api/v1/auth/logout", nil, nil)
	assert.Equal(t, http.StatusNoContent, w.Code)
}
