package model

import (
	"testing"

	"github.com/spf13/viper"
	"gorm.io/gorm"
)

func postMedia(mediaType, url string) Media {
	return Media{Type: mediaType, Full: url, Post: Post{Model: gorm.Model{ID: 7}, Subscription: Subscription{Username: "creator"}}}
}

func messageMedia(mediaType, url string) MessageMedia {
	return MessageMedia{Type: mediaType, Src: url, Message: Message{Model: gorm.Model{ID: 8}, Subscription: Subscription{Username: "creator"}}}
}

func checkPath(t *testing.T, m StorableMedia, want string) {
	t.Helper()
	if got := m.Path(); got != want {
		t.Errorf("saved as %q, want %q", got, want)
	}
}

func TestEachPostAndMessageHasAFolder(t *testing.T) {
	checkPath(t, postMedia("photo", "https://cdn/x/a.jpg?expires=1"), "/creator/posts/7/a.jpg")
	checkPath(t, messageMedia("video", "https://cdn/x/b.mp4?expires=1"), "/creator/messages/8/b.mp4")
}

func TestSortByTypeHasAFolderPerKind(t *testing.T) {
	viper.Set("downloads.sort-by-type", true)
	t.Cleanup(func() { viper.Set("downloads.sort-by-type", nil) })

	checkPath(t, postMedia("photo", "https://cdn/x/a.jpg?expires=1"), "/creator/pictures/7_a.jpg")
	checkPath(t, postMedia("video", "https://cdn/x/b.mp4"), "/creator/videos/7_b.mp4")
	checkPath(t, postMedia("gif", "https://cdn/x/c.mp4"), "/creator/videos/7_c.mp4")
	checkPath(t, postMedia("audio", "https://cdn/x/d.mp3"), "/creator/audio/7_d.mp3")
	checkPath(t, postMedia("new kind", "https://cdn/x/e.bin"), "/creator/other/7_e.bin")
	checkPath(t, messageMedia("photo", "https://cdn/x/a.jpg"), "/creator/pictures/8_a.jpg")
	checkPath(t, messageMedia("video", "https://cdn/x/b.mp4"), "/creator/videos/8_b.mp4")
}
