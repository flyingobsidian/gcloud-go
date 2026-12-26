package cli

import (
	"net/url"
	"strings"
	"testing"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func TestAuthLoginURLLoginHint(t *testing.T) {
	cfg := &oauth2.Config{ClientID: "id", Endpoint: google.Endpoint, RedirectURL: "http://127.0.0.1:1"}
	for account, want := range map[string]string{"": "", "user@example.com": "user@example.com"} {
		u, err := url.Parse(authLoginURL(cfg, "st", account))
		if err != nil {
			t.Fatal(err)
		}
		q := u.Query()
		if got := q.Get("login_hint"); got != want {
			t.Errorf("account %q: login_hint = %q, want %q", account, got, want)
		}
		if q.Get("access_type") != "offline" || q.Get("prompt") != "consent" || q.Get("state") != "st" {
			t.Errorf("account %q: query = %v", account, q)
		}
	}
}

func TestAuthValidateLoginAccount(t *testing.T) {
	if err := authValidateLoginAccount("", "a@example.com"); err != nil {
		t.Errorf("no requested account: %v", err)
	}
	if err := authValidateLoginAccount("A@Example.com", "a@example.com"); err != nil {
		t.Errorf("case-insensitive match: %v", err)
	}
	err := authValidateLoginAccount("a@example.com", "b@example.com")
	want := "You attempted to log in as account [a@example.com] but the received credentials were for account [b@example.com].\n\n" +
		"Please check that your browser is logged in as account [a@example.com] and that you are using the correct browser profile."
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestAuthLoginAcceptsOneAccountName(t *testing.T) {
	g := newAuthCmds(legacyTestInvocation())
	if !strings.HasPrefix(g.authLoginCmd.Use, "login [ACCOUNT_NAME]") {
		t.Errorf("Use = %q", g.authLoginCmd.Use)
	}
	if err := g.authLoginCmd.Args(g.authLoginCmd, []string{"a", "b"}); err == nil {
		t.Error("two positionals accepted")
	}
	if err := g.authLoginCmd.Args(g.authLoginCmd, []string{"a"}); err != nil {
		t.Errorf("one positional: %v", err)
	}
}
