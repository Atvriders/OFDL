package cmd

import (
	"os"
	"runtime"
	"testing"
)

func TestConfigIsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows doesn't have these file permissions")
	}
	t.Chdir(t.TempDir())
	if err := configInitCmd.RunE(configInitCmd, nil); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat("ofdl.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("ofdl.yaml, which holds the login, has permissions %o", mode)
	}
}
