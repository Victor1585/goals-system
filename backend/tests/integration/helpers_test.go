package integration_test

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"goals-system/backend/internal/config"
	"goals-system/backend/internal/database"
	"goals-system/backend/internal/router"
	"goals-system/backend/internal/testutil"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type testServer struct {
	engine *gin.Engine
	db     *gorm.DB
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db := testutil.NewTestDB(t)

	cfg := &config.Config{
		Env:              "test",
		DBType:           "sqlite",
		JWTAccessSecret:  "test-access-secret-32-chars-long!!",
		JWTRefreshSecret: "test-refresh-secret-32-chars-long!",
		AccessTokenTTL:   15 * 60 * 1000000000,  // 15 min
		RefreshTokenTTL:  7 * 24 * 3600 * 1000000000, // 7 days
		FrontendOrigin:   "http://localhost:5173",
		BcryptCost:       4, // fast bcrypt for tests
	}

	if err := database.RunMigrations(db); err != nil {
		t.Fatalf("migration: %v", err)
	}

	engine := router.Setup(cfg, db)
	return &testServer{engine: engine, db: db}
}

func (s *testServer) do(method, path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	s.engine.ServeHTTP(w, req)
	return w
}

func (s *testServer) bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

func decodeJSON(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var result map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v\nbody: %s", err, w.Body.String())
	}
	return result
}
