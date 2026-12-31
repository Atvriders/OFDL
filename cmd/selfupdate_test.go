package cmd

import "testing"

func TestSelfUpdateRefusesLocalBuild(t *testing.T) {
	if err := selfUpdateCmd.RunE(selfUpdateCmd, nil); err == nil {
		t.Fatal("a local build would have been replaced by the official release")
	}
}
