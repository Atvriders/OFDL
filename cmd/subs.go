package cmd

import (
	"errors"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ofdl/ofdl/cmd/gui"
	"github.com/spf13/cobra"
)

var subsCmd = &cobra.Command{
	Use:     "subscriptions",
	Aliases: []string{"subs"},
	Short:   "Pick which users to scrape and download",
	Long: `Pick which users to scrape and download

Opens a list of the users you're subscribed to. Only the ones picked there are
scraped and downloaded. New subscriptions are picked until you drop them.

Run "ofdl scrape subs" first to get the list.
`,
	PersistentPreRunE: UseOFDL,
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := OFDL.Data.GetSubscriptions()
		if err != nil {
			return err
		}
		if len(s) == 0 {
			return errors.New("there are no users to pick from yet; run `ofdl scrape subs` first")
		}

		App.ProvideValue(s)
		var g *gui.SubsGUI
		if err := App.Resolve(&g); err != nil {
			return err
		}

		if _, err := tea.NewProgram(g).Run(); err != nil {
			return err
		}
		return g.Err
	},
}

func init() {
	CLI.AddCommand(subsCmd)
}
