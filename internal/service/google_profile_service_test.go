package service

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"google-profile-open/internal/config"
	"google-profile-open/internal/dto"
	"google-profile-open/internal/model"
)

type repoStub struct {
	profiles []model.GoogleProfile
	total    int64
}

func (r repoStub) FindForOpen(_ context.Context, _ dto.GoogleProfileCriteria, _ dto.Pageable) ([]model.GoogleProfile, int64, error) {
	return r.profiles, r.total, nil
}

func (r repoStub) Health(_ context.Context) error {
	return nil
}

func TestOpenProfile_NoBrowser(t *testing.T) {
	svc := NewGoogleProfileService(repoStub{profiles: []model.GoogleProfile{{ID: 1, ProfileID: "P1", WindowPosition: "--window-position=0,0"}}, total: 1}, &config.Config{OpenBrowserEnabled: false})
	rows, total, summary, err := svc.OpenProfile(context.Background(), dto.GoogleProfileCriteria{}, dto.Pageable{Page: 0, Size: 10}, dto.OpenProfileRequest{URLs: []string{"https://google.com"}})
	if err != nil {
		t.Fatalf("OpenProfile error: %v", err)
	}
	if total != 1 || len(rows) != 1 {
		t.Fatalf("unexpected result total=%d rows=%d", total, len(rows))
	}
	if summary.Enabled {
		t.Fatalf("expected open summary disabled")
	}
}

func TestBuildChromeArgs_WithWindowPosition(t *testing.T) {
	profile := model.GoogleProfile{ProfileID: "Profile 1", WindowPosition: "--window-position=0,0 --window-size=1280,720"}
	url := "https://mail.google.com"

	got := buildChromeArgs(profile, url, "")
	want := []string{"--profile-directory=Profile 1", "--new-window", "--window-position=0,0", "--window-size=1280,720", "https://mail.google.com"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected args\nwant=%v\ngot=%v", want, got)
	}
}

func TestBuildChromeArgs_UrlWithAmpersandStaysSingleArg(t *testing.T) {
	profile := model.GoogleProfile{ProfileID: "Profile 2", WindowPosition: "--window-position=800,0"}
	url := "https://example.com/?a=1&b=2"

	got := buildChromeArgs(profile, url, "")

	if got[len(got)-1] != url {
		t.Fatalf("expected url to remain unchanged, got=%s", got[len(got)-1])
	}
}

func TestDiagnoseOpenProfiles_ChecksProfileDirs(t *testing.T) {
	tempRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tempRoot, "Default"), 0o755); err != nil {
		t.Fatalf("mkdir default profile: %v", err)
	}

	svc := NewGoogleProfileService(repoStub{profiles: []model.GoogleProfile{{ID: 1, ProfileID: "Default"}, {ID: 2, ProfileID: "Profile 99"}}, total: 2}, &config.Config{ChromePath: "C:/does-not-matter/chrome.exe", ChromeUserDataDir: tempRoot})

	rows, total, diagnose, err := svc.DiagnoseOpenProfiles(context.Background(), dto.GoogleProfileCriteria{}, dto.Pageable{Page: 0, Size: 10})
	if err != nil {
		t.Fatalf("DiagnoseOpenProfiles error: %v", err)
	}
	if total != 2 || len(rows) != 2 {
		t.Fatalf("unexpected result total=%d rows=%d", total, len(rows))
	}
	if !diagnose.UserDataDirExists {
		t.Fatalf("expected user data dir to exist")
	}
	if diagnose.ExistingProfiles != 1 || diagnose.MissingProfiles != 1 {
		t.Fatalf("unexpected diagnose counts existing=%d missing=%d", diagnose.ExistingProfiles, diagnose.MissingProfiles)
	}
}
