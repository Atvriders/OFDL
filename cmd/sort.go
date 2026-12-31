package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"

	"github.com/ofdl/ofdl/model"
	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var sortCmd = &cobra.Command{
	Use:   "sort",
	Short: "Put videos and pictures in separate folders",
	Long: `Put videos and pictures in separate folders

This command moves the files you have already downloaded, so that all pictures of
a user are in one folder and all videos in another:

  downloads/anna/pictures/123_abc.jpg
  downloads/anna/videos/456_def.mp4

The number is the ID of the post or message. "downloads.sort-by-type" is set to
true, so that later downloads go to the same folders.

Files are looked for in "downloads.local.root". Only files that OFDL downloaded
are moved, and never over another file.
`,
	Args:              cobra.NoArgs,
	PersistentPreRunE: UseOFDL,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !viper.GetBool("downloads.sort-by-type") {
			viper.Set("downloads.sort-by-type", true)
			if err := viper.WriteConfig(); err != nil {
				return err
			}
			fmt.Println("downloads.sort-by-type is now true, so later downloads will be sorted too")
		}

		types, err := OFDL.FileTypes()
		if err != nil {
			return err
		}
		root, err := filepath.Abs(filepath.Join(viper.GetString("downloads.local.root"), "/"))
		if err != nil {
			return err
		}
		moved, failed := sortFiles(root, types)
		fmt.Printf("Files moved in %s: %d\n", root, moved)
		if failed > 0 {
			return fmt.Errorf("%d of %d files couldn't be moved", failed, moved+failed)
		}
		return nil
	},
}

// sortFiles moves every file that is in the folder of a post or message to the
// one for its kind. types has the type of the files that OFDL downloads.
//
// It goes by the folders and not by the posts in the database, because a media
// that is in several posts is stored with only one of them, and because users can
// change their names.
func sortFiles(root string, types map[string]string) (moved, failed int) {
	disk := os.DirFS(root)
	for _, group := range []string{"posts", "messages"} {
		dirs, _ := fs.Glob(disk, "*/"+group+"/*")
		if len(dirs) == 0 {
			continue
		}
		bar := progressbar.Default(int64(len(dirs)), "Sorting "+group)
		for _, dir := range dirs {
			bar.Add(1)
			id, err := strconv.ParseUint(path.Base(dir), 10, 64)
			if err != nil {
				continue // not the folder of a post or message
			}
			files, err := fs.ReadDir(disk, dir)
			if err != nil {
				failed++
				fmt.Fprintf(os.Stderr, "\n%s\n", err)
				continue
			}

			username := path.Dir(path.Dir(dir))
			for _, file := range files {
				mediaType, known := types[file.Name()]
				if !known {
					continue
				}
				to := model.SortedPath(username, uint(id), mediaType, file.Name())
				if err := moveFile(filepath.Join(root, dir, file.Name()), filepath.Join(root, to)); err != nil {
					failed++
					fmt.Fprintf(os.Stderr, "\n%s\n", err)
					continue
				}
				moved++
			}
			removeEmpty(filepath.Join(root, dir))
			removeEmpty(filepath.Join(root, path.Dir(dir)))
		}
	}
	return moved, failed
}

// moveFile moves a file, but never over another one.
func moveFile(from, to string) error {
	if _, err := os.Lstat(to); err == nil {
		return fmt.Errorf("%s stays where it is, because %s already exists", from, to)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.Rename(from, to)
}

// removeEmpty removes a folder if nothing is in it.
func removeEmpty(dir string) {
	// os.Remove fails for a folder with files, but not for a link to one
	if info, err := os.Lstat(dir); err == nil && info.IsDir() {
		os.Remove(dir)
	}
}

func init() {
	CLI.AddCommand(sortCmd)
}
