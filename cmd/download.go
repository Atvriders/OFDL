package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/ofdl/ofdl/model"
	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var downloadCmd = &cobra.Command{
	Use:     "download",
	Aliases: []string{"dl"},
	Short:   "Download media",
	Long: `Download media

OFDL uses your configured Downloader (Local or Aria2) to manage downloads.
After you've configured your downloader, this command will queue up to
"downloads.batch-size" downloaded media. Once a media has successfully
downloaded (or queued, in the case of Aria2), it will be marked as downloaded
in the database. If you run this command again, it will only queue up media that
has not been downloaded yet.

Only the users picked in "ofdl subs" are downloaded. Use --user to download
others just this once.

Every post and message gets a folder of its own. Use --sort-by-type, or set
"downloads.sort-by-type" to true, to put all videos of a user in one folder and
all pictures in another. "ofdl sort" does that for the files you already have too.

Adjust the "downloads.batch-size" flag to control how many media are downloaded
at once.
`,
	PersistentPreRunE: UseOFDL,
	RunE: func(cmd *cobra.Command, args []string) error {
		users, err := pickedUsers()
		if err != nil {
			return err
		}

		// A failed post shouldn't hold up the messages
		return errors.Join(downloadPosts(users), downloadMessages(users))
	},
}

var downloadPostsCmd = &cobra.Command{
	Use:     "media-posts",
	Short:   "Download media posts",
	Aliases: []string{"media", "mp"},
	RunE: func(cmd *cobra.Command, args []string) error {
		users, err := pickedUsers()
		if err != nil {
			return err
		}

		return downloadPosts(users)
	},
}

var downloadMessagesCmd = &cobra.Command{
	Use:     "messages",
	Short:   "Download messages",
	Aliases: []string{"msg"},
	RunE: func(cmd *cobra.Command, args []string) error {
		users, err := pickedUsers()
		if err != nil {
			return err
		}

		return downloadMessages(users)
	},
}

func downloadPosts(users []*model.Subscription) error {
	missing, err := OFDL.GetMissingMedia(users, viper.GetInt("downloads.batch-size"))
	if err != nil {
		return err
	}
	return downloadAll(missing, "Downloading media")
}

func downloadMessages(users []*model.Subscription) error {
	missing, err := OFDL.GetMissingMessageMedia(users, viper.GetInt("downloads.batch-size"))
	if err != nil {
		return err
	}
	return downloadAll(missing, "Downloading message media")
}

// downloadAll downloads every media. One that fails is reported and stays
// queued for the next run, so it doesn't hold up the rest.
func downloadAll(media []model.DownloadableMedia, description string) error {
	bar := progressbar.Default(int64(len(media)), description)
	skipped, failed := 0, 0
	for _, m := range media {
		if m.URL() == "" {
			skipped++
		}
	}
	for err := range OFDL.Downloader.DownloadMany(media) {
		if err != nil {
			failed++
			fmt.Fprintf(os.Stderr, "\n%s\n", err)
		}
		bar.Add(1)
	}

	if skipped > 0 {
		fmt.Printf("%d skipped: OnlyFans gives no file for media that is locked or copy-protected\n", skipped)
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d downloads failed and stay queued; if their links expired, run `ofdl scrape` and download again", failed, len(media))
	}
	return nil
}

func init() {
	downloadCmd.AddCommand(downloadPostsCmd)
	downloadCmd.AddCommand(downloadMessagesCmd)
	CLI.AddCommand(downloadCmd)

	addUserFlag(downloadCmd)
	downloadCmd.PersistentFlags().Bool("sort-by-type", false, "Put videos and pictures in separate folders")
	viper.BindPFlag("downloads.sort-by-type", downloadCmd.PersistentFlags().Lookup("sort-by-type"))

	downloadCmd.PersistentFlags().String("downloader", "", "Download method (local, aria2)")
	viper.BindPFlag("downloads.downloader", downloadCmd.PersistentFlags().Lookup("downloader"))
	downloadCmd.PersistentFlags().Int("batch-size", 1000, "Number of media to download at once")
	viper.BindPFlag("downloads.batch-size", downloadCmd.PersistentFlags().Lookup("batch-size"))

	downloadCmd.PersistentFlags().String("local-root", "", "Root directory for Local downloads")
	viper.BindPFlag("downloads.local.root", downloadCmd.PersistentFlags().Lookup("local-root"))

	downloadCmd.PersistentFlags().String("aria2-address", "", "Aria2 WebSocket RPC Address")
	viper.BindPFlag("downloads.aria2.address", downloadCmd.PersistentFlags().Lookup("aria2-address"))
	downloadCmd.PersistentFlags().String("aria2-secret", "", "Aria2 RPC Secret")
	viper.BindPFlag("downloads.aria2.secret", downloadCmd.PersistentFlags().Lookup("aria2-secret"))
	downloadCmd.PersistentFlags().String("aria2-root", "", "Root directory for Aria2 downloads")
	viper.BindPFlag("downloads.aria2.root", downloadCmd.PersistentFlags().Lookup("aria2-root"))
}
