//go:build integration

package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/shin-lang/auth-service/internal/config"
	"github.com/shin-lang/auth-service/internal/database"
	"github.com/shin-lang/auth-service/internal/router"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// Integration test chạy auth-service đầy đủ trên Postgres thật (qua testcontainers).
// Chạy: cd auth-service && go test -tags=integration ./tests/...
func TestAuthService_Integration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	container, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("auth_db"),
		tcpostgres.WithUsername("auth"),
		tcpostgres.WithPassword("authpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = container.Terminate(context.Background())
	})

	host, err := container.Host(ctx)
	require.NoError(t, err)
	port, err := container.MappedPort(ctx, "5432/tcp")
	require.NoError(t, err)

	cfg := &config.Config{
		AppPort:     "0",
		DBHost:      host,
		DBPort:      port.Port(),
		DBUser:      "auth",
		DBPassword:  "authpass",
		DBName:      "auth_db",
		JWTSecret:   "integration-test-secret",
		JWTTTLHours: 1,
	}

	db, err := database.Connect(cfg)
	require.NoError(t, err)
	require.NoError(t, database.Migrate(db))

	r := router.New(cfg, db)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)

	doReq := func(method, path string, body any, headers map[string]string) *http.Response {
		var rdr *bytes.Buffer = &bytes.Buffer{}
		if body != nil {
			_ = json.NewEncoder(rdr).Encode(body)
		}
		req, err := http.NewRequest(method, srv.URL+path, rdr)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		return resp
	}

	t.Run("register then login then me", func(t *testing.T) {
		email := fmt.Sprintf("u%d@example.com", time.Now().UnixNano())
		resp := doReq("POST", "/api/v1/auth/register", map[string]any{
			"email":    email,
			"password": "strongpass123",
		}, nil)
		require.Equal(t, http.StatusCreated, resp.StatusCode)
		var reg map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&reg))
		_ = resp.Body.Close()
		token, _ := reg["token"].(string)
		assert.NotEmpty(t, token)

		resp = doReq("POST", "/api/v1/auth/login", map[string]any{
			"email":    email,
			"password": "strongpass123",
		}, nil)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		_ = resp.Body.Close()

		resp = doReq("GET", "/api/v1/auth/me", nil, map[string]string{
			"Authorization": "Bearer " + token,
		})
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		body := make([]byte, 4096)
		n, _ := resp.Body.Read(body)
		_ = resp.Body.Close()
		assert.True(t, strings.Contains(string(body[:n]), email))
	})

	t.Run("register duplicate returns 409", func(t *testing.T) {
		email := fmt.Sprintf("dup%d@example.com", time.Now().UnixNano())
		payload := map[string]any{"email": email, "password": "strongpass123"}
		r1 := doReq("POST", "/api/v1/auth/register", payload, nil)
		_ = r1.Body.Close()
		require.Equal(t, http.StatusCreated, r1.StatusCode)

		r2 := doReq("POST", "/api/v1/auth/register", payload, nil)
		_ = r2.Body.Close()
		assert.Equal(t, http.StatusConflict, r2.StatusCode)
	})
}
