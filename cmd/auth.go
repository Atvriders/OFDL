package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/storage"
	"github.com/chromedp/chromedp"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Obtain and populate Auth Config with Chromium",
	Long: `Obtain and populate Auth Config with Chromium

Once you've configured Chromium, quit your browser and run this command. It will
open a new browser window, and prompt you to login to OnlyFans. Once you've
logged in, the window will close. The command will then populate your
configuration with the necessary values.

If you can't get the auth helper to work properly, you can always manually
configure authentication. Follow the instructions at the link below to obtain
the correct values.

https://github.com/DIGITALCRIMINALS/UltimaScraper#running-the-app-locally
`,
	RunE: func(cmd *cobra.Command, args []string) error {
		opts := []chromedp.ExecAllocatorOption{
			chromedp.ExecPath(viper.GetString("chromium.exec")),
			chromedp.UserDataDir(viper.GetString("chromium.profile")),
		}
		allocatorContext, cancel := chromedp.NewExecAllocator(cmd.Context(), opts...)
		defer cancel()

		ctx, cancel := chromedp.NewContext(allocatorContext)
		defer cancel()

		fmt.Println("Look for a new browser window and login to the website!")

		var userAgent string
		var xBc string
		return chromedp.Run(ctx,
			chromedp.Navigate(`https://onlyfans.com/`),
			chromedp.WaitVisible(`//a[@href="/posts/create"]`),

			chromedp.Evaluate(`navigator.userAgent`, &userAgent),
			chromedp.Evaluate(`localStorage.getItem('bcTokenSha')`, &xBc),
			chromedp.ActionFunc(func(ctx context.Context) error {
				viper.Set("auth.user-agent", userAgent)
				viper.Set("auth.x-bc", xBc)

				c, err := storage.GetCookies().Do(ctx)
				if err != nil {
					return err
				}

				userID, cookie, err := loginFromCookies(c)
				if err != nil {
					return err
				}
				viper.Set("auth.user-id", userID)
				viper.Set("auth.cookie", cookie)

				// Writing keeps the permissions of an existing file. Some network
				// drives can't change them, which shouldn't stop the login.
				os.Chmod(viper.ConfigFileUsed(), 0o600)
				if err := viper.WriteConfig(); err != nil {
					return err
				}
				fmt.Printf("Login saved in %s\nKeep that file private: anyone who has it can use your account.\n", viper.ConfigFileUsed())
				return nil
			}),
		)
	},
}

// loginFromCookies returns the user ID and the Cookie header from the site's own
// cookies. Some are set for .onlyfans.com and others, including the session, for
// onlyfans.com only.
func loginFromCookies(cookies []*network.Cookie) (userID, header string, err error) {
	own := lo.Filter(cookies, func(c *network.Cookie, _ int) bool {
		return strings.TrimPrefix(c.Domain, ".") == "onlyfans.com"
	})
	values := lo.Associate(own, func(c *network.Cookie) (string, string) { return c.Name, c.Value })
	if values["auth_id"] == "" || values["sess"] == "" {
		return "", "", errors.New("the login cookies (auth_id and sess) weren't found, so nothing was saved")
	}

	return values["auth_id"], strings.Join(lo.Map(own, func(c *network.Cookie, _ int) string {
		return fmt.Sprintf("%s=%s", c.Name, c.Value)
	}), "; "), nil
}

func init() {
	CLI.AddCommand(authCmd)

	authCmd.Flags().String("chromium", "", "Path to chromium executable")
	viper.BindPFlag("chromium.exec", authCmd.Flags().Lookup("chromium"))
	authCmd.Flags().String("profile", "", "Path to chromium userdata")
	viper.BindPFlag("chromium.profile", authCmd.Flags().Lookup("profile"))
}
