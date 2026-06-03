package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"google-profile-open/internal/dto"
	"google-profile-open/internal/middleware"
	"google-profile-open/internal/model"
	"google-profile-open/internal/service"
)

type GoogleProfileHandler struct {
	service service.GoogleProfileService
}

func NewGoogleProfileHandler(service service.GoogleProfileService) *GoogleProfileHandler {
	return &GoogleProfileHandler{service: service}
}

func (h *GoogleProfileHandler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.POST("/google-profiles/open", h.OpenProfile)
		api.POST("/google-profiles/open/diagnose", h.DiagnoseOpenProfile)
	}
	r.GET("/health", h.Health)
}

func (h *GoogleProfileHandler) OpenProfile(c *gin.Context) {
	criteria, err := dto.ParseCriteria(c)
	if err != nil {
		c.Error(middleware.APIError{Status: http.StatusBadRequest, Code: "invalid_query", Message: err.Error()})
		return
	}

	pageable, err := dto.ParsePageable(c)
	if err != nil {
		c.Error(middleware.APIError{Status: http.StatusBadRequest, Code: "invalid_pageable", Message: err.Error()})
		return
	}

	var req dto.OpenProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(middleware.APIError{Status: http.StatusBadRequest, Code: "invalid_body", Message: err.Error()})
		return
	}

	rows, total, openSummary, err := h.service.OpenProfile(c.Request.Context(), criteria, pageable, req)
	if err != nil {
		c.Error(middleware.APIError{Status: http.StatusInternalServerError, Code: "open_profile_failed", Message: err.Error()})
		return
	}

	meta := dto.BuildPageMeta(pageable, total)
	c.Header("X-Total-Count", strconv.FormatInt(total, 10))
	c.Header("X-Open-Enabled", strconv.FormatBool(openSummary.Enabled))
	c.Header("X-Open-Total-Attempts", strconv.Itoa(openSummary.TotalAttempts))
	c.Header("X-Open-Success-Count", strconv.Itoa(openSummary.SuccessCount))
	c.Header("X-Open-Failed-Count", strconv.Itoa(openSummary.FailedCount))
	c.JSON(http.StatusOK, dto.OpenProfileResponse[model.GoogleProfile]{Data: rows, Meta: meta, Open: openSummary})
}

func (h *GoogleProfileHandler) Health(c *gin.Context) {
	status, err := h.service.Health(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, status)
		return
	}
	c.JSON(http.StatusOK, status)
}

func (h *GoogleProfileHandler) DiagnoseOpenProfile(c *gin.Context) {
	criteria, err := dto.ParseCriteria(c)
	if err != nil {
		c.Error(middleware.APIError{Status: http.StatusBadRequest, Code: "invalid_query", Message: err.Error()})
		return
	}

	pageable, err := dto.ParsePageable(c)
	if err != nil {
		c.Error(middleware.APIError{Status: http.StatusBadRequest, Code: "invalid_pageable", Message: err.Error()})
		return
	}

	rows, total, diagnose, err := h.service.DiagnoseOpenProfiles(c.Request.Context(), criteria, pageable)
	if err != nil {
		c.Error(middleware.APIError{Status: http.StatusInternalServerError, Code: "diagnose_open_profile_failed", Message: err.Error()})
		return
	}

	meta := dto.BuildPageMeta(pageable, total)
	c.Header("X-Total-Count", strconv.FormatInt(total, 10))
	c.Header("X-Chrome-Path-Exists", strconv.FormatBool(diagnose.ChromePathExists))
	c.Header("X-User-Data-Dir-Exists", strconv.FormatBool(diagnose.UserDataDirExists))
	c.Header("X-Existing-Profiles", strconv.Itoa(diagnose.ExistingProfiles))
	c.Header("X-Missing-Profiles", strconv.Itoa(diagnose.MissingProfiles))
	c.JSON(http.StatusOK, dto.OpenProfileDiagnoseResponse[model.GoogleProfile]{Data: rows, Meta: meta, Diagnose: diagnose})
}
