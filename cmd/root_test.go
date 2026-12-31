package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/defval/di"
)

// runCLI runs a command without anything it needs, so it fails when it starts.
func runCLI(t *testing.T, args ...string) string {
	t.Helper()
	app, err := di.New()
	if err != nil {
		t.Fatal(err)
	}
	App = app
	var out bytes.Buffer
	CLI.SetOut(&out)
	CLI.SetErr(&out)
	CLI.SetArgs(args)
	t.Cleanup(func() {
		App = nil
		CLI.SetOut(nil)
		CLI.SetErr(nil)
		CLI.SetArgs(nil)
	})
	if err := CLI.Execute(); err == nil {
		t.Fatal("the command didn't fail")
	}
	return out.String()
}

// The help would push the error out of sight.
func TestFailedCommandShowsOnlyTheError(t *testing.T) {
	if out := runCLI(t, "stats"); !strings.Contains(out, "Error:") || strings.Contains(out, "Usage:") {
		t.Errorf("printed %q, want just the error", out)
	}
}

func TestMistypedCommandShowsTheHelp(t *testing.T) {
	if out := runCLI(t, "download", "--usr", "anna"); !strings.Contains(out, "Error:") || !strings.Contains(out, "--user") {
		t.Errorf("printed %q, want the error and the options", out)
	}
}
