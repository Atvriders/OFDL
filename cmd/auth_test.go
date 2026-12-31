package cmd

import (
	"testing"

	"github.com/chromedp/cdproto/network"
)

func TestLoginFromCookies(t *testing.T) {
	c := func(name, value, domain string) *network.Cookie {
		return &network.Cookie{Name: name, Value: value, Domain: domain}
	}
	cases := []struct {
		name    string
		cookies []*network.Cookie
		userID  string
		header  string
	}{
		{"session for this host only", []*network.Cookie{c("sess", "other", ".example.com"), c("auth_id", "12345", "onlyfans.com"), c("sess", "abc", "onlyfans.com"), c("__cf_bm", "x", ".onlyfans.com")}, "12345", "auth_id=12345; sess=abc; __cf_bm=x"},
		{"session for the whole domain", []*network.Cookie{c("auth_id", "12345", ".onlyfans.com"), c("sess", "abc", ".onlyfans.com")}, "12345", "auth_id=12345; sess=abc"},
		{"not logged in", []*network.Cookie{c("sess", "abc", "onlyfans.com")}, "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			userID, header, err := loginFromCookies(tc.cookies)
			if (err != nil) != (tc.userID == "") {
				t.Fatalf("error = %v", err)
			}
			if userID != tc.userID || header != tc.header {
				t.Fatalf("got user %q and cookies %q, want %q and %q", userID, header, tc.userID, tc.header)
			}
		})
	}
}
