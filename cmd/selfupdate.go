package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/blang/semver"
	"github.com/rhysd/go-github-selfupdate/selfupdate"
	"github.com/spf13/cobra"
)

var selfUpdateCmd = &cobra.Command{
	Use:   "selfupdate",
	Short: "Update to the latest version of ofdl",
	RunE: func(cmd *cobra.Command, args []string) error {
		v, err := semver.Parse(Version[1:])
		if err != nil {
			return fmt.Errorf("%q isn't a released version; updating would replace it with the latest release, which may be older", Version)
		}
		// The release is searched for a file with this exact name, so use the name
		// on disk: Windows also runs OFDL.exe when you type ofdl
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		if exe, err = filepath.EvalSymlinks(exe); err != nil {
			return err
		}
		latest, err := selfupdate.UpdateCommand(exe, v, "Atvriders/OFDL")
		if err != nil {
			return err
		}

		if latest.Version.Equals(v) {
			// latest version is the same as current version. It means current binary is up to date.
			log.Println("Current binary is the latest version", Version)
		} else {
			log.Println("Successfully updated to version", latest.Version)
			log.Println("Release note:\n", latest.ReleaseNotes)
		}
		return nil
	},
}

func init() {
	CLI.AddCommand(selfUpdateCmd)
}
