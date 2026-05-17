package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shin-lang/auth-service/internal/config"
	"github.com/shin-lang/auth-service/internal/model"
	"github.com/shin-lang/auth-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared&_pragma=foreign_keys(1)"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.User{}))
	return db
}

func newTestRouter(t *testing.T) (*gin.Engine, *AuthHandler) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)
	cfg := &config.Config{JWTSecret: "test-secret-do-not-use-in-prod", JWTTTLHours: 1}
	svc := service.NewAuth(cfg, db)
	h := NewAuth(svc, cfg)

	r := gin.New()
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)
	r.GET("/me", h.Me)
	return r, h
}

func doJSON(r *gin.Engine, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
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
	r.ServeHTTP(w, req)
	return w
}

func TestRegister_Success(t *testing.T) {
	r, _ := newTestRouter(t)
	w := doJSON(r, "POST", "/register", map[string]any{
		"email":        "alice@example.com",
		"password":     "strongpass123",
		"display_name": "Alice",
	}, nil)
	assert.Equal(t, http.StatusCreated, w.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotEmpty(t, resp["token"])
	assert.NotNil(t, resp["user"])
}

func TestRegister_DuplicateEmail(t *testing.T) {
	r, _ := newTestRouter(t)
	payload := map[string]any{"email": "bob@example.com", "password": "strongpass123"}
	w1 := doJSON(r, "POST", "/register", payload, nil)
	require.Equal(t, http.StatusCreated, w1.Code)

	w2 := doJSON(r, "POST", "/register", payload, nil)
	assert.Equal(t, http.StatusConflict, w2.Code)
}

func TestRegister_WeakPassword(t *testing.T) {
	r, _ := newTestRouter(t)
	w := doJSON(r, "POST", "/register", map[string]any{
		"email":    "carol@example.com",
		"password": "short",
	}, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestLogin_Success(t *testing.T) {
	r, _ := newTestRouter(t)
	doJSON(r, "POST", "/register", map[string]any{
		"email":    "dave@example.com",
		"password": "strongpass123",
	}, nil)

	w := doJSON(r, "POST", "/login", map[string]any{
		"email":    "dave@example.com",
		"password": "strongpass123",
	}, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestLogin_WrongPassword(t *testing.T) {
	r, _ := newTestRouter(t)
	doJSON(r, "POST", "/register", map[string]any{
		"email":    "eve@example.com",
		"password": "strongpass123",
	}, nil)

	w := doJSON(r, "POST", "/login", map[string]any{
		"email":    "eve@example.com",
		"password": "wrongwrongwrong",
	}, nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestMe_WithValidToken(t *testing.T) {
	r, _ := newTestRouter(t)
	w := doJSON(r, "POST", "/register", map[string]any{
		"email":    "frank@example.com",
		"password": "strongpass123",
	}, nil)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	token := resp["token"].(string)

	w2 := doJSON(r, "GET", "/me", nil, map[string]string{"Authorization": "Bearer " + token})
	assert.Equal(t, http.StatusOK, w2.Code)
}

func TestMe_NoToken(t *testing.T) {
	r, _ := newTestRouter(t)
	w := doJSON(r, "GET", "/me", nil, nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
