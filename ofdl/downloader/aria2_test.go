package downloader

import (
	"testing"

	"github.com/spf13/viper"
)

func TestAria2FolderFollowsItsSystem(t *testing.T) {
	t.Cleanup(func() { viper.Set("downloads.aria2.platform", nil) })
	for _, c := range []struct{ platform, root, dir string }{
		{"linux", "/downloads", "/downloads/sub"},
		{"windows", `D:\Downloads`, `D:\Downloads\sub`},
	} {
		viper.Set("downloads.aria2.platform", c.platform)
		d := &Aria2Downloader{root: c.root}
		if dir, name := d.target(&fakeMedia{}); dir != c.dir || name != "file.jpg" {
			t.Errorf("%s: saved in %q as %q, want %q and file.jpg", c.platform, dir, name, c.dir)
		}
	}
}
