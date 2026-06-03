package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"google-profile-open/internal/dto"
	"google-profile-open/internal/model"
)

type fakeService struct{}

func (f fakeService) OpenProfile(_ context.Context, _ dto.GoogleProfileCriteria, pageable dto.Pageable, _ dto.OpenProfileRequest) ([]model.GoogleProfile, int64, dto.OpenSummary, error) {
	return []model.GoogleProfile{{ID: 1, ProfileID: "Profile 1", WindowPosition: "--window-position=0,0", CreateAt: time.Now()}}, 1, dto.OpenSummary{Enabled: false}, nil
}

func (f fakeService) DiagnoseOpenProfiles(_ context.Context, _ dto.GoogleProfileCriteria, pageable dto.Pageable) ([]model.GoogleProfile, int64, dto.OpenDiagnoseSummary, error) {
	return []model.GoogleProfile{{ID: 1, ProfileID: "Profile 1", WindowPosition: "--window-position=0,0", CreateAt: time.Now()}}, 1, dto.OpenDiagnoseSummary{ChromePathExists: true, UserDataDirExists: true, ExistingProfiles: 1}, nil
}

func (f fakeService) Health(_ context.Context) (map[string]any, error) {
	return map[string]any{"app": "up", "db": "up"}, nil
}

func TestOpenProfileHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewGoogleProfileHandler(fakeService{})
	h.RegisterRoutes(r)

	payload, _ := json.Marshal(map[string]any{"urls": []string{"https://google.com"}})
	req := httptest.NewRequest(http.MethodPost, "/api/google-profiles/open?page=0&size=10&profileId=Profile", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
}

func TestDiagnoseOpenProfileHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewGoogleProfileHandler(fakeService{})
	h.RegisterRoutes(r)

	req := httptest.NewRequest(http.MethodPost, "/api/google-profiles/open/diagnose?page=0&size=10&profileId=Profile", nil)
	resp := httptest.NewRecorder()

	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	if got := resp.Header().Get("X-Existing-Profiles"); got != "1" {
		t.Fatalf("expected X-Existing-Profiles=1, got %s", got)
	}
}
