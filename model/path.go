package model

import (
	"fmt"

	"github.com/spf13/viper"
)

// savePath is where a media is saved, below the download folder: in a folder for
// its post or message or, with downloads.sort-by-type, in one for its kind.
func savePath(sub Subscription, group string, id uint, mediaType, filename string) string {
	if viper.GetBool("downloads.sort-by-type") {
		return SortedPath(sub.Username, id, mediaType, filename)
	}
	return fmt.Sprintf("/%s/%s/%d/%s", sub.Username, group, id, filename)
}

// SortedPath is where a media is saved with downloads.sort-by-type. The ID of its
// post or message goes in front of the name, so that files can't overwrite each
// other and those of one post stay together.
func SortedPath(username string, id uint, mediaType, filename string) string {
	return fmt.Sprintf("/%s/%s/%d_%s", username, typeFolder(mediaType), id, filename)
}

func typeFolder(mediaType string) string {
	switch mediaType {
	case "photo":
		return "pictures"
	case "video", "gif": // OnlyFans turns GIFs into videos
		return "videos"
	case "audio":
		return "audio"
	default:
		return "other"
	}
}
