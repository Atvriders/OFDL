package data

import (
	"path/filepath"
	"testing"

	"github.com/ofdl/ofdl/model"
	"github.com/ofdl/ofdl/model/query"
	"github.com/ofdl/ofdl/ofdl/onlyfans"
	"github.com/spf13/viper"
)

func testData(t *testing.T) *GormOFDLData {
	t.Helper()
	viper.Set("database", filepath.Join(t.TempDir(), "test.sqlite"))
	db, err := model.NewDB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if s, err := db.DB(); err == nil {
			s.Close()
		}
	})
	return &GormOFDLData{DB: db, Query: query.Use(db)}
}

func savePost(t *testing.T, o *GormOFDLData, url string) model.Media {
	t.Helper()
	p := onlyfans.MediaPost{ID: 10, PostedAt: "2026-01-01T00:00:00+00:00", Media: []onlyfans.Media{{ID: 100, Type: "photo", Full: url}}}
	p.Author.ID = 1
	if err := o.SaveMediaPost(p); err != nil {
		t.Fatal(err)
	}
	var m model.Media
	if err := o.DB.First(&m, 100).Error; err != nil {
		t.Fatal(err)
	}
	return m
}

func saveMessage(t *testing.T, o *GormOFDLData, url string) model.MessageMedia {
	t.Helper()
	if err := o.SaveMessage(1, onlyfans.Message{ID: 20, CreatedAt: "2026-01-01T00:00:00+00:00", Media: []onlyfans.MessageMedia{{ID: 200, Type: "photo", CanView: true, Src: &url}}}); err != nil {
		t.Fatal(err)
	}
	var m model.MessageMedia
	if err := o.DB.First(&m, 200).Error; err != nil {
		t.Fatal(err)
	}
	return m
}

func TestRescrapeRefreshesPostLink(t *testing.T) {
	o := testData(t)
	savePost(t, o, "https://cdn/a.jpg?expires=1")
	if m := savePost(t, o, "https://cdn/a.jpg?expires=2"); m.Full != "https://cdn/a.jpg?expires=2" {
		t.Fatalf("link is still %q", m.Full)
	}
}

func TestRescrapeRefreshesMessageLink(t *testing.T) {
	o := testData(t)
	saveMessage(t, o, "https://cdn/b.jpg?expires=1")
	if m := saveMessage(t, o, "https://cdn/b.jpg?expires=2"); m.Src != "https://cdn/b.jpg?expires=2" {
		t.Fatalf("link is still %q", m.Src)
	}
}

func TestRescrapeKeepsMediaMarkedDownloaded(t *testing.T) {
	o := testData(t)
	m := savePost(t, o, "https://cdn/a.jpg?expires=1")
	if err := m.MarkDownloaded(o.DB); err != nil {
		t.Fatal(err)
	}
	if m := savePost(t, o, "https://cdn/a.jpg?expires=2"); m.DownloadedAt == nil {
		t.Fatal("a re-scrape marked downloaded media as missing")
	}
}
