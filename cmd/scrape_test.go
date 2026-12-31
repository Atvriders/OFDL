package cmd

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ofdl/ofdl/model"
	"github.com/ofdl/ofdl/ofdl/onlyfans"
	"gorm.io/gorm"
)

// twoPageAPI has post 2 on the first page and post 1 on the second, with fresh
// links. Both pages are older than testSubscription's head marker.
type twoPageAPI struct {
	onlyfans.OnlyFansAPI
	requests int
}

func (a *twoPageAPI) GetMediaPosts(uid int, before *string) (*onlyfans.PaginatedList[onlyfans.MediaPost], error) {
	a.requests++
	id := 2
	page := &onlyfans.PaginatedList[onlyfans.MediaPost]{HasMore: true, HeadMarker: "200", TailMarker: "100"}
	if before != nil {
		id = 1
		page.HasMore, page.HeadMarker, page.TailMarker = false, "100", "50"
	}
	page.Counters.MediasCount = 2
	p := onlyfans.MediaPost{ID: id, Media: []onlyfans.Media{{ID: id, Type: "photo", Full: fmt.Sprintf("https://cdn/%d.jpg?fresh", id)}}}
	p.Author.ID = uid
	page.List = []onlyfans.MediaPost{p}
	return page, nil
}

func scrapeAgain(t *testing.T, downloadedAt *time.Time) (requests int, link string) {
	t.Helper()
	db := useTestOFDL(t)
	if err := db.Create(&model.Post{Model: gorm.Model{ID: 1}, Subscription: testSubscription(), Medias: []model.Media{{Model: gorm.Model{ID: 1}, Type: "photo", Full: "https://cdn/1.jpg?expired", DownloadedAt: downloadedAt}}}).Error; err != nil {
		t.Fatal(err)
	}
	api := &twoPageAPI{}
	OFDL.OnlyFans = api
	if err := scrapeMediaPostsCmd.RunE(scrapeMediaPostsCmd, nil); err != nil {
		t.Fatal(err)
	}
	var m model.Media
	if err := db.First(&m, 1).Error; err != nil {
		t.Fatal(err)
	}
	return api.requests, m.Full
}

func TestScrapeRefreshesOldLinksStillQueued(t *testing.T) {
	if requests, link := scrapeAgain(t, nil); requests != 2 || !strings.HasSuffix(link, "?fresh") {
		t.Fatalf("asked for %d of 2 pages and the queued link is %q", requests, link)
	}
}

func TestScrapeStopsEarlyWhenNothingIsQueued(t *testing.T) {
	now := time.Now()
	if requests, _ := scrapeAgain(t, &now); requests != 1 {
		t.Fatalf("asked for %d pages, want 1", requests)
	}
}
