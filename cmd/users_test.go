package cmd

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ofdl/ofdl/model"
	"github.com/ofdl/ofdl/ofdl/onlyfans"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

// useTwoUsers stores a post and a message of each of two users. The first one
// comes first in the database, but isn't picked.
func useTwoUsers(t *testing.T) *gorm.DB {
	t.Helper()
	db := useTestOFDL(t)
	url := mediaServer(t)
	for i, name := range []string{"dropped", "picked"} {
		id := uint(i + 1)
		for _, row := range []any{
			&model.Subscription{Model: gorm.Model{ID: id}, Name: name, Username: name},
			&model.Post{Model: gorm.Model{ID: id}, SubscriptionID: id, Medias: []model.Media{{Model: gorm.Model{ID: id}, Type: "photo", Full: url + "/" + name + ".jpg"}}},
			&model.Message{Model: gorm.Model{ID: id}, SubscriptionID: id, Medias: []model.MessageMedia{{Model: gorm.Model{ID: id}, Type: "video", Src: url + "/" + name + ".mp4"}}},
		} {
			if err := db.Create(row).Error; err != nil {
				t.Fatal(err)
			}
		}
	}
	drop(t, db, "dropped")
	return db
}

func drop(t *testing.T, db *gorm.DB, username string) {
	t.Helper()
	if err := db.Model(&model.Subscription{}).Where("username = ?", username).Update("enabled", false).Error; err != nil {
		t.Fatal(err)
	}
}

// useUserOption acts as if --user was given.
func useUserOption(t *testing.T, usernames ...string) {
	t.Helper()
	onlyUsers = usernames
	t.Cleanup(func() { onlyUsers = nil })
}

// whilePrinting runs a command and returns what it printed.
func whilePrinting(t *testing.T, run func() error) (string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	err = run()
	os.Stdout = stdout
	w.Close()
	printed, _ := io.ReadAll(r)
	return string(printed), err
}

func checkSaved(t *testing.T, want ...string) {
	t.Helper()
	root := filepath.Dir(viper.GetString("database"))
	var got []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), "test.sqlite") {
			return err
		}
		rel, err := filepath.Rel(root, path)
		got = append(got, filepath.ToSlash(rel))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("saved %q, want %q", got, want)
	}
}

func TestOnlyPickedUsersAreDownloaded(t *testing.T) {
	useTwoUsers(t)
	viper.Set("downloads.batch-size", 1) // the dropped user mustn't use up the batch
	if err := downloadCmd.RunE(downloadCmd, nil); err != nil {
		t.Error(err)
	}
	checkSaved(t, "picked/messages/2/picked.mp4", "picked/posts/2/picked.jpg")
}

func TestUserOptionDownloadsThatUserOnly(t *testing.T) {
	useTwoUsers(t)
	useUserOption(t, "@Dropped")
	if err := downloadCmd.RunE(downloadCmd, nil); err != nil {
		t.Error(err)
	}
	checkSaved(t, "dropped/messages/1/dropped.mp4", "dropped/posts/1/dropped.jpg")
}

func TestUnknownUserStopsTheDownload(t *testing.T) {
	useTwoUsers(t)
	useUserOption(t, "picked", "nobody")
	if err := downloadCmd.RunE(downloadCmd, nil); err == nil || !strings.Contains(err.Error(), "nobody") {
		t.Errorf("error = %v, want it to name the unknown user", err)
	}
	checkSaved(t)
}

func TestNoPickedUsersIsAnError(t *testing.T) {
	db := useTwoUsers(t)
	drop(t, db, "picked")
	if err := downloadCmd.RunE(downloadCmd, nil); err == nil || !strings.Contains(err.Error(), "ofdl subs") {
		t.Errorf("error = %v, want it to say how to pick users", err)
	}
}

func TestSortByTypeSavesInSeparateFolders(t *testing.T) {
	useTwoUsers(t)
	viper.Set("downloads.sort-by-type", true)
	t.Cleanup(func() { viper.Set("downloads.sort-by-type", nil) })
	if err := downloadCmd.RunE(downloadCmd, nil); err != nil {
		t.Error(err)
	}
	checkSaved(t, "picked/pictures/2_picked.jpg", "picked/videos/2_picked.mp4")
}

// typeDownload acts as if these words were typed after `ofdl download`.
func typeDownload(t *testing.T, words ...string) error {
	t.Helper()
	onlyUsers = nil
	t.Cleanup(func() { onlyUsers = nil })
	if err := downloadCmd.ParseFlags(words); err != nil {
		t.Fatal(err)
	}
	return downloadCmd.ValidateArgs(downloadCmd.Flags().Args())
}

func TestUserNamesCanBeSeparatedAnyWay(t *testing.T) {
	useTwoUsers(t)
	for _, words := range [][]string{
		{"--user", "picked,dropped"},
		{"--user", "picked, dropped"},
		{"--user", "picked,", "dropped"},
		{"--user", "picked", "dropped"},
		{"--user", "picked", "--user", "dropped"},
	} {
		if err := typeDownload(t, words...); err != nil {
			t.Errorf("%q: %v", words, err)
			continue
		}
		users, err := pickedUsers()
		if err != nil {
			t.Errorf("%q: %v", words, err)
			continue
		}
		var got []string
		for _, u := range users {
			got = append(got, u.Username)
		}
		if want := []string{"picked", "dropped"}; !slices.Equal(got, want) {
			t.Errorf("%q names %q, want %q", words, got, want)
		}
	}
}

// Ignoring the name would download everyone who is picked.
func TestNameWithoutTheUserOptionIsAnError(t *testing.T) {
	if err := typeDownload(t, "anna"); err == nil || !strings.Contains(err.Error(), "anna") {
		t.Errorf("error = %v, want it to mention the name", err)
	}
	if err := scrapeMediaPostsCmd.ValidateArgs([]string{"anna"}); err == nil {
		t.Error("ofdl scrape media-posts ignores a name")
	}
}

// userAPI has no posts or messages. It remembers whose were asked for.
type userAPI struct {
	onlyfans.OnlyFansAPI
	posts, messages []int
}

func (a *userAPI) GetMediaPosts(uid int, _ *string) (*onlyfans.PaginatedList[onlyfans.MediaPost], error) {
	a.posts = append(a.posts, uid)
	return &onlyfans.PaginatedList[onlyfans.MediaPost]{}, nil
}

func (a *userAPI) GetMessages(uid int, _ *int) (*onlyfans.PagableList[onlyfans.Message], error) {
	a.messages = append(a.messages, uid)
	return &onlyfans.PagableList[onlyfans.Message]{}, nil
}

func checkScraped(t *testing.T, want ...int) {
	t.Helper()
	api := &userAPI{}
	OFDL.OnlyFans = api
	if err := scrapeMediaPostsCmd.RunE(scrapeMediaPostsCmd, nil); err != nil {
		t.Error(err)
	}
	if err := scrapeMessagesCmd.RunE(scrapeMessagesCmd, nil); err != nil {
		t.Error(err)
	}
	if !slices.Equal(api.posts, want) || !slices.Equal(api.messages, want) {
		t.Errorf("scraped the posts of %v and the messages of %v, want %v", api.posts, api.messages, want)
	}
}

func TestOnlyPickedUsersAreScraped(t *testing.T) {
	useTwoUsers(t)
	checkScraped(t, 2)
}

func TestUserOptionScrapesThatUserOnly(t *testing.T) {
	useTwoUsers(t)
	useUserOption(t, "dropped")
	checkScraped(t, 1)
}

func TestMediaWithoutAFileIsReported(t *testing.T) {
	db := useTwoUsers(t)
	if err := db.Create(&model.Media{Model: gorm.Model{ID: 9}, PostID: 2, Type: "video"}).Error; err != nil {
		t.Fatal(err)
	}

	printed, err := whilePrinting(t, func() error { return downloadCmd.RunE(downloadCmd, nil) })
	if err != nil {
		t.Error(err)
	}
	if !strings.Contains(printed, "1 skipped") {
		t.Errorf("printed %q, want it to say that 1 was skipped", printed)
	}
}
