package testutil

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"google-profile-open/internal/model"
)

func NewSQLiteTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dbName := strings.ReplaceAll(t.Name(), "/", "_")
	dsn := fmt.Sprintf("file:%s_%d?mode=memory&cache=shared", dbName, time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	if err := db.Exec(`CREATE TABLE email (id INTEGER PRIMARY KEY, email TEXT NOT NULL);`).Error; err != nil {
		t.Fatalf("create email: %v", err)
	}
	if err := db.Exec(`
		CREATE TABLE google_profile (
			id INTEGER PRIMARY KEY,
			computer_id INTEGER NULL,
			profile_id TEXT NOT NULL,
			status INTEGER NULL,
			description TEXT NULL,
			create_at DATETIME NOT NULL,
			window_position TEXT NOT NULL,
			email_id INTEGER NULL
		);
	`).Error; err != nil {
		t.Fatalf("create google_profile: %v", err)
	}

	now := time.Now().UTC()
	db.Exec(`INSERT INTO email (id, email) VALUES (1, 'owner1@example.com'), (2, 'owner2@example.com');`)
	db.Exec(`INSERT INTO google_profile (id, computer_id, profile_id, status, description, create_at, window_position, email_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, 1, 1, "Profile 1", 1, "desc", now.Add(-2*time.Hour), "--window-position=0,0", 1)
	db.Exec(`INSERT INTO google_profile (id, computer_id, profile_id, status, description, create_at, window_position, email_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, 2, 1, "Profile 2", 0, "desc", now.Add(-1*time.Hour), "--window-position=10,10", 2)

	return db
}

func NewProfile(id int64, profileID string) model.GoogleProfile {
	return model.GoogleProfile{ID: id, ProfileID: profileID, WindowPosition: "--window-position=0,0", CreateAt: time.Now().UTC()}
}
