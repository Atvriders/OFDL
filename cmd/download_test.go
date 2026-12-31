package cmd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ofdl/ofdl/model"
	"github.com/ofdl/ofdl/model/query"
	"github.com/ofdl/ofdl/ofdl"
	"github.com/ofdl/ofdl/ofdl/data"
	"github.com/ofdl/ofdl/ofdl/downloader"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

// useTestOFDL points the commands at an empty database and a local downloader.
func useTestOFDL(t *testing.T) *gorm.DB {
	t.Helper()
	dir := t.TempDir()
	viper.Set("database", filepath.Join(dir, "test.sqlite"))
	viper.Set("downloads.batch-size", 100)
	viper.Set("downloads.local.root", dir)
	db, err := model.NewDB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if s, err := db.DB(); err == nil {
			s.Close()
		}
	})
	dl, err := downloader.NewLocalDownloader(db, dir)
	if err != nil {
		t.Fatal(err)
	}
	q := query.Use(db)
	OFDL = &ofdl.OFDL{DB: db, Query: q, Data: &data.GormOFDLData{DB: db, Query: q}, Downloader: dl}
	return db
}

// mediaServer refuses links containing "dead", as the CDN does once they expire.
func mediaServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "dead") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Write([]byte("ok"))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func testSubscription() model.Subscription {
	return model.Subscription{Model: gorm.Model{ID: 1}, Name: "Creator", Username: "creator", HeadMarker: "300"}
}

func TestDeadLinkDoesNotStopOtherDownloads(t *testing.T) {
	db := useTestOFDL(t)
	url := mediaServer(t)
	post := model.Post{Model: gorm.Model{ID: 1}, Subscription: testSubscription()}
	for i := uint(1); i <= 12; i++ {
		name := fmt.Sprintf("/ok-%d.jpg", i)
		if i == 1 {
			name = "/dead.jpg"
		}
		post.Medias = append(post.Medias, model.Media{Model: gorm.Model{ID: i}, Type: "photo", Full: url + name})
	}
	if err := db.Create(&post).Error; err != nil {
		t.Fatal(err)
	}

	err := downloadPostsCmd.RunE(downloadPostsCmd, nil)
	if err == nil || !strings.Contains(err.Error(), "1 of 12") {
		t.Errorf("error = %v, want it to say that 1 of 12 downloads failed", err)
	}
	var left []model.Media
	if err := db.Where("downloaded_at IS NULL").Find(&left).Error; err != nil {
		t.Fatal(err)
	}
	if len(left) != 1 || left[0].ID != 1 {
		t.Fatalf("%d media still queued, want only the dead one", len(left))
	}
}

func TestFailedPostDoesNotStopMessages(t *testing.T) {
	db := useTestOFDL(t)
	url := mediaServer(t)
	if err := db.Create(&model.Post{Model: gorm.Model{ID: 1}, Subscription: testSubscription(), Medias: []model.Media{{Model: gorm.Model{ID: 1}, Type: "photo", Full: url + "/dead.jpg"}}}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Message{Model: gorm.Model{ID: 1}, SubscriptionID: 1, Medias: []model.MessageMedia{{Model: gorm.Model{ID: 1}, Type: "photo", Src: url + "/ok.jpg"}}}).Error; err != nil {
		t.Fatal(err)
	}

	if err := downloadCmd.RunE(downloadCmd, nil); err == nil {
		t.Error("the failed post wasn't reported")
	}
	var mm model.MessageMedia
	if err := db.First(&mm, 1).Error; err != nil {
		t.Fatal(err)
	}
	if mm.DownloadedAt == nil {
		t.Fatal("the message wasn't downloaded")
	}
}
