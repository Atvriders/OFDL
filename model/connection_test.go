package model

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
)

// Each finished download is recorded in the database, five at a time. One that
// waits longer than SQLite's own limit must still get its turn.
func TestWriteWaitsForItsTurn(t *testing.T) {
	viper.Set("database", filepath.Join(t.TempDir(), "test.sqlite")+"?_pragma=busy_timeout(100)")
	db, err := NewDB()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if s, err := db.DB(); err == nil {
			s.Close()
		}
	}()

	first := db.Begin()
	if err := first.Create(&Subscription{Username: "first"}).Error; err != nil {
		t.Fatal(err)
	}
	committed := make(chan error, 1)
	time.AfterFunc(500*time.Millisecond, func() { committed <- first.Commit().Error })

	if err := db.Create(&Subscription{Username: "second"}).Error; err != nil {
		t.Errorf("second write: %v", err)
	}
	if err := <-committed; err != nil {
		t.Errorf("first write: %v", err)
	}
}
