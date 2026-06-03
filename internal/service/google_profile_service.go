package service

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"google-profile-open/internal/config"
	"google-profile-open/internal/dto"
	"google-profile-open/internal/model"
	"google-profile-open/internal/repository"
)

type GoogleProfileService interface {
	OpenProfile(ctx context.Context, criteria dto.GoogleProfileCriteria, pageable dto.Pageable, req dto.OpenProfileRequest) ([]model.GoogleProfile, int64, dto.OpenSummary, error)
	DiagnoseOpenProfiles(ctx context.Context, criteria dto.GoogleProfileCriteria, pageable dto.Pageable) ([]model.GoogleProfile, int64, dto.OpenDiagnoseSummary, error)
	Health(ctx context.Context) (map[string]any, error)
}

type googleProfileService struct {
	repo repository.GoogleProfileRepository
	cfg  *config.Config
}

func NewGoogleProfileService(repo repository.GoogleProfileRepository, cfg *config.Config) GoogleProfileService {
	return &googleProfileService{repo: repo, cfg: cfg}
}

func (s *googleProfileService) OpenProfile(ctx context.Context, criteria dto.GoogleProfileCriteria, pageable dto.Pageable, req dto.OpenProfileRequest) ([]model.GoogleProfile, int64, dto.OpenSummary, error) {
	profiles, total, err := s.repo.FindForOpen(ctx, criteria, pageable)
	if err != nil {
		return nil, 0, dto.OpenSummary{}, err
	}

	summary := dto.OpenSummary{
		Enabled:       s.cfg.OpenBrowserEnabled,
		RequestedURLs: len(req.URLs),
		Profiles:      len(profiles),
		Attempts:      make([]dto.OpenAttempt, 0, len(req.URLs)*len(profiles)),
	}

	if s.cfg.OpenBrowserEnabled {
		for _, url := range req.URLs {
			for _, profile := range profiles {
				if strings.TrimSpace(profile.ProfileID) == "" {
					summary.FailedCount++
					summary.Attempts = append(summary.Attempts, dto.OpenAttempt{
						ProfileID: profile.ProfileID,
						URL:       url,
						Status:    "failed",
						Error:     "empty profileId",
					})
					continue
				}
				if err := s.launchChrome(profile, url); err != nil {
					summary.FailedCount++
					summary.Attempts = append(summary.Attempts, dto.OpenAttempt{
						ProfileID: profile.ProfileID,
						URL:       url,
						Status:    "failed",
						Error:     err.Error(),
					})
					log.Printf("open_profile_failed profile_id=%s url=%s error=%v", profile.ProfileID, url, err)
					continue
				}

				summary.SuccessCount++
				summary.Attempts = append(summary.Attempts, dto.OpenAttempt{
					ProfileID: profile.ProfileID,
					URL:       url,
					Status:    "success",
				})
			}
		}
	}

	summary.TotalAttempts = summary.SuccessCount + summary.FailedCount

	return profiles, total, summary, nil
}

func (s *googleProfileService) Health(ctx context.Context) (map[string]any, error) {
	if err := s.repo.Health(ctx); err != nil {
		return map[string]any{"app": "up", "db": "down"}, err
	}
	return map[string]any{"app": "up", "db": "up"}, nil
}

func (s *googleProfileService) DiagnoseOpenProfiles(ctx context.Context, criteria dto.GoogleProfileCriteria, pageable dto.Pageable) ([]model.GoogleProfile, int64, dto.OpenDiagnoseSummary, error) {
	profiles, total, err := s.repo.FindForOpen(ctx, criteria, pageable)
	if err != nil {
		return nil, 0, dto.OpenDiagnoseSummary{}, err
	}

	chromePath := strings.TrimSpace(s.cfg.ChromePath)
	userDataDir := s.resolveChromeUserDataDir()

	summary := dto.OpenDiagnoseSummary{
		OpenEnabled: s.cfg.OpenBrowserEnabled,
		ChromePath:  chromePath,
		UserDataDir: userDataDir,
		Profiles:    len(profiles),
		Details:     make([]dto.DiagnoseProfile, 0, len(profiles)),
	}

	if chromePath != "" {
		if _, err := os.Stat(chromePath); err == nil {
			summary.ChromePathExists = true
		}
	}

	if userDataDir != "" {
		if stat, err := os.Stat(userDataDir); err == nil && stat.IsDir() {
			summary.UserDataDirExists = true
		}
	}

	for _, profile := range profiles {
		detail := dto.DiagnoseProfile{ProfileID: profile.ProfileID}

		if strings.TrimSpace(profile.ProfileID) == "" {
			detail.Error = "empty profileId"
			summary.MissingProfiles++
			summary.Details = append(summary.Details, detail)
			continue
		}

		if userDataDir == "" {
			detail.Error = "chrome user data dir is empty"
			summary.MissingProfiles++
			summary.Details = append(summary.Details, detail)
			continue
		}

		profileDirPath := filepath.Join(userDataDir, profile.ProfileID)
		detail.ProfileDir = profileDirPath
		if stat, err := os.Stat(profileDirPath); err == nil && stat.IsDir() {
			detail.Exists = true
			summary.ExistingProfiles++
		} else {
			detail.Error = "profile directory not found"
			summary.MissingProfiles++
		}

		summary.Details = append(summary.Details, detail)
	}

	return profiles, total, summary, nil
}

func (s *googleProfileService) launchChrome(profile model.GoogleProfile, url string) error {
	chromePath := strings.TrimSpace(s.cfg.ChromePath)
	if chromePath == "" {
		return fmt.Errorf("chrome path is empty")
	}
	if _, err := os.Stat(chromePath); err != nil {
		return fmt.Errorf("chrome executable not found: %s", chromePath)
	}

	userDataDir := s.resolveChromeUserDataDir()
	if userDataDir != "" {
		profileDirPath := filepath.Join(userDataDir, profile.ProfileID)
		if _, err := os.Stat(profileDirPath); err != nil {
			return fmt.Errorf("chrome profile directory not found: %s", profileDirPath)
		}
	}

	args := buildChromeArgs(profile, url, userDataDir)
	cmd := exec.Command(chromePath, args...)

	if err := cmd.Start(); err != nil {
		return err
	}
	return nil
}

func (s *googleProfileService) resolveChromeUserDataDir() string {
	if dir := strings.TrimSpace(s.cfg.ChromeUserDataDir); dir != "" {
		return dir
	}

	if runtime.GOOS != "windows" {
		return ""
	}

	localAppData := strings.TrimSpace(os.Getenv("LOCALAPPDATA"))
	if localAppData == "" {
		return ""
	}

	return filepath.Join(localAppData, "Google", "Chrome", "User Data")
}

func buildChromeArgs(profile model.GoogleProfile, url, userDataDir string) []string {
	args := []string{fmt.Sprintf("--profile-directory=%s", profile.ProfileID), "--new-window"}

	if strings.TrimSpace(userDataDir) != "" {
		args = append(args, fmt.Sprintf("--user-data-dir=%s", userDataDir))
	}

	if strings.TrimSpace(profile.WindowPosition) != "" {
		args = append(args, strings.Fields(profile.WindowPosition)...)
	}

	args = append(args, url)
	return args
}
