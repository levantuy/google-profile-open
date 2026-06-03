package repository

import (
	"context"
	"testing"

	"google-profile-open/internal/dto"
	"google-profile-open/testutil"
)

func TestFindForOpen_FilterAndPaging(t *testing.T) {
	db := testutil.NewSQLiteTestDB(t)
	repo := NewGoogleProfileRepository(db)

	status := 1
	criteria := dto.GoogleProfileCriteria{Status: &status}
	pageable := dto.Pageable{Page: 0, Size: 10, Sort: []dto.SortField{{Field: "id", Asc: true}}}

	rows, total, err := repo.FindForOpen(context.Background(), criteria, pageable)
	if err != nil {
		t.Fatalf("FindForOpen error: %v", err)
	}
	if total != 1 {
		t.Fatalf("expected total 1, got %d", total)
	}
	if len(rows) != 1 || rows[0].ProfileID != "Profile 1" {
		t.Fatalf("unexpected rows: %+v", rows)
	}
}
