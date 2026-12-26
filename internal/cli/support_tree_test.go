package cli

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// TestSupportTreeDump writes gcloud-go's command tree to the file named by
// $GCLOUD_GO_SUPPORT_TREE, for scripts/support/generate.py: each visible
// command path with its own visible flags, whether it has subcommands and
// whether it is a stub, plus the global (persistent) and root-only flags.
// It is skipped unless the variable is set.
func TestSupportTreeDump(t *testing.T) {
	out := os.Getenv("GCLOUD_GO_SUPPORT_TREE")
	if out == "" {
		t.Skip("GCLOUD_GO_SUPPORT_TREE not set")
	}
	visible := func(fs *pflag.FlagSet) []string {
		flags := []string{}
		fs.VisitAll(func(f *pflag.Flag) {
			if !f.Hidden && f.Name != "help" {
				flags = append(flags, "--"+f.Name)
			}
		})
		sort.Strings(flags)
		return flags
	}
	root := newRootCmd(legacyTestInvocation())
	// cobra only adds --version to the root when the command executes.
	root.InitDefaultVersionFlag()
	type entry struct {
		Flags []string `json:"flags"`
		Group bool     `json:"group"`
		Stub  bool     `json:"stub"`
	}
	commands := map[string]entry{}
	var walk func(c *cobra.Command, path []string)
	walk = func(c *cobra.Command, path []string) {
		for _, sub := range c.Commands() {
			if sub.Hidden || sub.Name() == "help" || sub.Name() == "completion" {
				continue
			}
			p := append(append([]string{}, path...), sub.Name())
			commands[strings.Join(p, " ")] = entry{
				Flags: visible(sub.LocalNonPersistentFlags()),
				Group: sub.HasSubCommands(),
				Stub:  sub.Annotations[stubAnnotation] == "true" || strings.HasPrefix(sub.Short, "Not yet implemented"),
			}
			walk(sub, p)
		}
	}
	walk(root, nil)
	data, err := json.MarshalIndent(map[string]any{
		"globals":   visible(root.PersistentFlags()),
		"rootFlags": visible(root.LocalNonPersistentFlags()),
		"commands":  commands,
	}, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		t.Fatal(err)
	}
}
