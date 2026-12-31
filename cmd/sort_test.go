package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ofdl/ofdl/model"
	"github.com/ofdl/ofdl/ofdl/onlyfans"
	"github.com/spf13/viper"
)

// useConfigFile keeps the settings that a command saves in a file of the test.
func useConfigFile(t *testing.T) (path string) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "ofdl.yaml")
	viper.SetConfigFile(path)
	t.Cleanup(func() {
		viper.SetConfigName("ofdl")
		viper.Set("downloads.sort-by-type", nil)
	})
	return path
}

// useDownloadedFiles downloads a picture of post 2 and a video of message 2 to
// folders of their own. It returns the download folder and the settings file.
func useDownloadedFiles(t *testing.T) (root, config string) {
	t.Helper()
	useTwoUsers(t)
	config = useConfigFile(t)
	if err := downloadCmd.RunE(downloadCmd, nil); err != nil {
		t.Fatal(err)
	}
	checkSaved(t, "picked/messages/2/picked.mp4", "picked/posts/2/picked.jpg")
	return viper.GetString("downloads.local.root"), config
}

func runSort(t *testing.T) (printed string, err error) {
	t.Helper()
	cmd, _, err := CLI.Find([]string{"sort"})
	if err != nil {
		t.Fatal(err)
	}
	return whilePrinting(t, func() error { return cmd.RunE(cmd, nil) })
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSortMovesFilesYouAlreadyHave(t *testing.T) {
	root, _ := useDownloadedFiles(t)
	// A download that breaks off leaves an empty folder
	if err := os.Mkdir(filepath.Join(root, "picked", "posts", "9"), 0o755); err != nil {
		t.Fatal(err)
	}
	printed, err := runSort(t)
	if err != nil {
		t.Error(err)
	}
	checkSaved(t, "picked/pictures/2_picked.jpg", "picked/videos/2_picked.mp4")
	if want := "Files moved in " + root + ": 2"; !strings.Contains(printed, want) {
		t.Errorf("printed %q, want %q", printed, want)
	}
	for _, dir := range []string{"posts", "messages"} {
		if _, err := os.Stat(filepath.Join(root, "picked", dir)); !os.IsNotExist(err) {
			t.Errorf("the empty folder %s is still there", dir)
		}
	}
}

func TestSortAppliesToLaterDownloads(t *testing.T) {
	_, config := useDownloadedFiles(t)
	printed, err := runSort(t)
	if err != nil {
		t.Error(err)
	}
	if !strings.Contains(printed, "downloads.sort-by-type") {
		t.Errorf("printed %q, want it to say that the setting changed", printed)
	}
	if b, err := os.ReadFile(config); !strings.Contains(string(b), "sort-by-type: true") {
		t.Errorf("the setting wasn't saved (%v):\n%s", err, b)
	}
	useUserOption(t, "dropped")
	if err := downloadCmd.RunE(downloadCmd, nil); err != nil {
		t.Error(err)
	}
	checkSaved(t, "dropped/pictures/1_dropped.jpg", "dropped/videos/1_dropped.mp4", "picked/pictures/2_picked.jpg", "picked/videos/2_picked.mp4")
}

// The same picture can be in several posts, but the database keeps only the one
// that was scraped last.
func TestSortFindsMediaThatWasPostedAgain(t *testing.T) {
	useDownloadedFiles(t)
	var m model.Media
	if err := OFDL.DB.First(&m, 2).Error; err != nil {
		t.Fatal(err)
	}
	again := onlyfans.MediaPost{ID: 7, Media: []onlyfans.Media{{ID: 2, Type: "photo", Full: m.Full}}}
	again.Author.ID = 2
	if err := OFDL.Data.SaveMediaPost(again); err != nil {
		t.Fatal(err)
	}
	if _, err := runSort(t); err != nil {
		t.Error(err)
	}
	checkSaved(t, "picked/pictures/2_picked.jpg", "picked/videos/2_picked.mp4")
}

func TestSortFindsFilesOfARenamedUser(t *testing.T) {
	useDownloadedFiles(t)
	if err := OFDL.Data.SaveSubscription(onlyfans.Subscription{ID: 2, Username: "renamed"}); err != nil {
		t.Fatal(err)
	}
	if _, err := runSort(t); err != nil {
		t.Error(err)
	}
	checkSaved(t, "picked/pictures/2_picked.jpg", "picked/videos/2_picked.mp4")
}

func TestSortTouchesOnlyFilesOfOFDL(t *testing.T) {
	root, _ := useDownloadedFiles(t)
	writeFile(t, filepath.Join(root, "picked", "posts", "2", "mine.jpg"), "mine")
	writeFile(t, filepath.Join(root, "picked", "posts", "best", "picked.jpg"), "my copy")
	writeFile(t, filepath.Join(root, "picked", "2", "picked.jpg"), "my copy")
	if _, err := runSort(t); err != nil {
		t.Error(err)
	}
	checkSaved(t, "picked/2/picked.jpg", "picked/pictures/2_picked.jpg", "picked/posts/2/mine.jpg", "picked/posts/best/picked.jpg", "picked/videos/2_picked.mp4")
}

// Closing the program while it downloads cuts a file off. The next download must
// replace it, and not leave it in the old folder.
func TestSortMovesFilesThatWereCutOff(t *testing.T) {
	root, _ := useDownloadedFiles(t)
	writeFile(t, filepath.Join(root, "dropped", "posts", "1", "dropped.jpg"), "cut")
	if _, err := runSort(t); err != nil {
		t.Error(err)
	}
	useUserOption(t, "dropped")
	if err := downloadPostsCmd.RunE(downloadPostsCmd, nil); err != nil {
		t.Error(err)
	}
	checkSaved(t, "dropped/pictures/1_dropped.jpg", "picked/pictures/2_picked.jpg", "picked/videos/2_picked.mp4")
	if b, _ := os.ReadFile(filepath.Join(root, "dropped", "pictures", "1_dropped.jpg")); string(b) != "ok" {
		t.Errorf("the file contains %q, want all of it", b)
	}
}

func TestSortNeverOverwritesAFile(t *testing.T) {
	root, _ := useDownloadedFiles(t)
	taken := filepath.Join(root, "picked", "pictures", "2_picked.jpg")
	writeFile(t, taken, "other")
	if _, err := runSort(t); err == nil || !strings.Contains(err.Error(), "1 of 2") {
		t.Errorf("error = %v, want it to say that 1 of 2 files wasn't moved", err)
	}
	checkSaved(t, "picked/pictures/2_picked.jpg", "picked/posts/2/picked.jpg", "picked/videos/2_picked.mp4")
	if b, _ := os.ReadFile(taken); string(b) != "other" {
		t.Errorf("the file that was there now contains %q", b)
	}
}

func TestSortCanRunAgain(t *testing.T) {
	useDownloadedFiles(t)
	for _, want := range []string{": 2\n", ": 0\n"} {
		if printed, err := runSort(t); err != nil || !strings.HasSuffix(printed, want) {
			t.Errorf("printed %q, error %v, want it to end with %q", printed, err, want)
		}
	}
	checkSaved(t, "picked/pictures/2_picked.jpg", "picked/videos/2_picked.mp4")
}

// Files that were moved while later downloads still go elsewhere would be a mess.
func TestSortMovesNothingIfTheSettingCannotBeSaved(t *testing.T) {
	root, _ := useDownloadedFiles(t)
	viper.SetConfigFile(filepath.Join(root, "no such folder", "ofdl.yaml"))
	if _, err := runSort(t); err == nil {
		t.Error("the setting wasn't saved, but there's no error")
	}
	checkSaved(t, "picked/messages/2/picked.mp4", "picked/posts/2/picked.jpg")
}

func TestSortKeepsLinkedFolders(t *testing.T) {
	root, _ := useDownloadedFiles(t)
	posts, elsewhere := filepath.Join(root, "picked", "posts"), filepath.Join(root, "elsewhere")
	if err := os.Rename(posts, elsewhere); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, posts); err != nil {
		t.Skip(err)
	}
	writeFile(t, filepath.Join(elsewhere, "9", "notes.txt"), "mine")
	if _, err := runSort(t); err != nil {
		t.Error(err)
	}
	checkSaved(t, "elsewhere/9/notes.txt", "picked/pictures/2_picked.jpg", "picked/posts", "picked/videos/2_picked.mp4")
}

// Ignoring the name would move the files of everyone.
func TestSortTakesNoNames(t *testing.T) {
	if err := sortCmd.ValidateArgs([]string{"anna"}); err == nil {
		t.Error("ofdl sort ignores a name")
	}
}
