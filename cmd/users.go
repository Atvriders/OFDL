package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ofdl/ofdl/model"
	"github.com/spf13/cobra"
)

// onlyUsers holds the usernames given with --user.
var onlyUsers []string

// addUserFlag adds --user to a command and its subcommands.
func addUserFlag(cmd *cobra.Command) {
	cmd.PersistentFlags().StringSliceVar(&onlyUsers, "user", nil, `Only these users, separated by commas (default: the ones picked in "ofdl subs")`)
	cmd.Args = userArgs
	for _, c := range cmd.Commands() {
		c.Args = userArgs
	}
}

// userArgs takes the words after --user as more names, so that "--user anna bea"
// and "--user anna, bea" do what they say. Any other word is a mistake.
func userArgs(cmd *cobra.Command, args []string) error {
	if len(onlyUsers) == 0 {
		return cobra.NoArgs(cmd, args)
	}
	onlyUsers = append(onlyUsers, args...)
	return nil
}

// pickedUsers returns the users to scrape or download: the ones given with
// --user, or else the ones picked in `ofdl subs`.
func pickedUsers() ([]*model.Subscription, error) {
	if len(onlyUsers) == 0 {
		subs, err := OFDL.Data.GetEnabledSubscriptions()
		if err == nil && len(subs) == 0 {
			err = errors.New("no users are picked; pick some with `ofdl subs`")
		}
		return subs, err
	}

	subs, err := OFDL.Data.GetSubscriptions()
	if err != nil {
		return nil, err
	}
	var picked []*model.Subscription
	for _, name := range onlyUsers {
		name = strings.TrimPrefix(strings.TrimSpace(name), "@")
		if name == "" {
			continue // the end of "anna,"
		}
		before := len(picked)
		for _, sub := range subs {
			if strings.EqualFold(sub.Username, name) {
				picked = append(picked, sub)
			}
		}
		if len(picked) == before {
			return nil, fmt.Errorf("no user is called %q; `ofdl scrape subs` updates the list of users", name)
		}
	}
	return picked, nil
}
