package cli

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestDataCatalogRemovedCommands(t *testing.T) {
	const entries = "This command has been removed. Please use `gcloud dataplex entries` instead."
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"entries", "star", "e", "--location", "us", "--entry-group", "g"}, entries},
		{[]string{"entries", "lookup", "--sql-resource", "x"}, entries},
		{[]string{"entry-groups", "list", "--location", "us"}, "This command has been removed. Please use `gcloud dataplex entry-groups` instead."},
		{[]string{"tag-templates", "fields", "delete", "f", "--location", "us", "--template", "t"}, "This command has been removed. Please use `gcloud dataplex aspect-types` instead."},
		{[]string{"tags", "list", "--location", "us", "--entry-group", "g", "--entry", "e"}, "This command has been removed. Please use `gcloud dataplex entries` instead. " +
			"Note that aspects - successors of tags - are part of the entry resource and are managed by `gcloud dataplex entries` command."},
		{[]string{"search", "foo", "--include-project-ids", "p"}, "This command has been removed. Please use `gcloud dataplex entries search` instead."},
	}
	for _, c := range cases {
		inv, stdout, _ := newTestInvocation(t, nil, "")
		args := append([]string{"data-catalog"}, c.args...)
		err := runInvocation(inv, append(args, "--project", "p")...)
		if err == nil {
			t.Errorf("%v: no error", args)
			continue
		}
		// The message is printed as is, with no trailing period or
		// authentication sentence.
		cmd, _, _ := newRootCmd(inv).Find(args)
		if got, want := inv.formatError(cmd, err), "ERROR: ("+commandDottedPath(cmd)+") "+c.want; got != want {
			t.Errorf("%v:\n got %q\nwant %q", args, got, want)
		}
		if stdout.Len() != 0 {
			t.Errorf("%v: stdout = %q", args, stdout)
		}
	}
}

func TestDataCatalogRemovedCommandsHidden(t *testing.T) {
	s := newDataCatalogCmds(legacyTestInvocation())
	visible := map[string]bool{}
	for _, c := range s.dataCatalogCmd.Commands() {
		if !c.Hidden {
			visible[c.Name()] = true
		}
	}
	if len(visible) != 1 || !visible["taxonomies"] {
		t.Errorf("visible data-catalog commands = %v, want only taxonomies", visible)
	}
	var check func(*cobra.Command)
	check = func(c *cobra.Command) {
		if !c.Hidden {
			t.Errorf("%s is not hidden", c.CommandPath())
		}
		for _, sub := range c.Commands() {
			check(sub)
		}
	}
	for _, g := range []*cobra.Command{s.dcEntriesCmd, s.dcEntryGroupsCmd, s.dcTTCmd, s.dcTagsCmd, s.dataCatalogSearchCmd} {
		check(g)
		if !strings.HasPrefix(g.Short, "(REMOVED) ") || !strings.HasPrefix(g.Long, "(REMOVED) This command has been removed.") {
			t.Errorf("%s: Short = %q, Long = %q", g.Name(), g.Short, g.Long)
		}
	}
}

func TestDataCatalogRemovedCommandsParseFirst(t *testing.T) {
	inv, _, _ := newTestInvocation(t, nil, "")
	err := runInvocation(inv, "data-catalog", "entries", "star", "--project", "p")
	if err == nil || strings.Contains(err.Error(), "has been removed") {
		t.Errorf("err = %v, want an argument error", err)
	}
}

func TestNotebooksOnlyLocations(t *testing.T) {
	assertSubcommands(t, newNotebooksCmd(legacyTestInvocation()), []string{"locations"})
}
