package cli

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func firebaseTestSubgroup(name string) *cobra.Command {
	grp := newFirebaseCmds(legacyTestInvocation())
	for _, c := range grp.firebaseTestCmd.Commands() {
		if c.Name() == name {
			return c
		}
	}
	return nil
}

func TestFirebaseTestAndroidSubgroups(t *testing.T) {
	g := firebaseTestSubgroup("android")
	if g == nil {
		t.Fatal("firebase test android missing")
	}
	assertSubcommands(t, g, []string{"locales", "models", "run", "versions"})
}

func TestFirebaseTestIosSubgroups(t *testing.T) {
	g := firebaseTestSubgroup("ios")
	if g == nil {
		t.Fatal("firebase test ios missing")
	}
	assertSubcommands(t, g, []string{"locales", "models", "run", "versions"})
}

func TestFirebaseTestNetworkProfilesSubcommands(t *testing.T) {
	g := firebaseTestSubgroup("network-profiles")
	if g == nil {
		t.Fatal("firebase test network-profiles missing")
	}
	assertSubcommands(t, g, []string{"describe", "list"})
}

func TestFirebaseTestAndroidLocalesList(t *testing.T) {
	g := firebaseTestSubgroup("android")
	for _, c := range g.Commands() {
		if c.Name() == "locales" {
			assertSubcommands(t, c, []string{"list"})
			return
		}
	}
	t.Fatal("firebase test android locales missing")
}

func TestFirebaseTestDeprecationWarning(t *testing.T) {
	for _, tc := range []struct {
		verbosity string
		want      bool
	}{{"warning", true}, {"info", true}, {"error", false}, {"none", false}} {
		inv, _, stderr := newTestInvocation(t, nil, "")
		root := newRootCmd(inv)
		// No project is configured, so the command fails after the warning.
		root.SetArgs([]string{"firebase", "test", "network-profiles", "list", "--verbosity", tc.verbosity})
		root.SilenceErrors = true
		root.SilenceUsage = true
		_ = root.ExecuteContext(t.Context())
		want := "WARNING: " + firebaseTestDeprecationWarning + "\n"
		if got := strings.HasPrefix(stderr.String(), want); got != tc.want {
			t.Errorf("verbosity %s: stderr = %q, want warning %v", tc.verbosity, stderr.String(), tc.want)
		}
	}
}

func TestFirebaseTestDeprecatedHelp(t *testing.T) {
	g := newFirebaseCmds(legacyTestInvocation()).firebaseTestCmd
	if !strings.HasPrefix(g.Short, "(DEPRECATED) ") || !strings.Contains(g.Long, firebaseTestDeprecationWarning) {
		t.Errorf("Short = %q, Long = %q", g.Short, g.Long)
	}
}
