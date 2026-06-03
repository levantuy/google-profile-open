package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"google-profile-open/internal/config"
	"google-profile-open/internal/repository"
	"google-profile-open/internal/service"
	"google-profile-open/testutil"
)

func TestOpenProfile_Integration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := testutil.NewSQLiteTestDB(t)
	repo := repository.NewGoogleProfileRepository(db)
	svc := service.NewGoogleProfileService(repo, &config.Config{OpenBrowserEnabled: false})
	h := NewGoogleProfileHandler(svc)

	r := gin.New()
	h.RegisterRoutes(r)

	body, _ := json.Marshal(map[string]any{"urls": []string{"https://example.com"}})
	req := httptest.NewRequest(http.MethodPost, "/api/google-profiles/open?page=0&size=10&status=1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	if got := resp.Header().Get("X-Total-Count"); got != "1" {
		t.Fatalf("expected X-Total-Count=1, got %s", got)
	}
	if got := resp.Header().Get("X-Open-Enabled"); got != "false" {
		t.Fatalf("expected X-Open-Enabled=false, got %s", got)
	}
	if got := resp.Header().Get("X-Open-Total-Attempts"); got != "0" {
		t.Fatalf("expected X-Open-Total-Attempts=0, got %s", got)
	}
}

func TestDiagnoseOpenProfile_Integration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := testutil.NewSQLiteTestDB(t)
	repo := repository.NewGoogleProfileRepository(db)
	svc := service.NewGoogleProfileService(repo, &config.Config{OpenBrowserEnabled: false, ChromePath: "C:/not-found/chrome.exe"})
	h := NewGoogleProfileHandler(svc)

	r := gin.New()
	h.RegisterRoutes(r)

	req := httptest.NewRequest(http.MethodPost, "/api/google-profiles/open/diagnose?page=0&size=10&status=1", nil)
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	if got := resp.Header().Get("X-Chrome-Path-Exists"); got != "false" {
		t.Fatalf("expected X-Chrome-Path-Exists=false, got %s", got)
	}
}
