package cli

import (
	"github.com/spf13/cobra"
)

// --- removed commands (#2316) ---
//
// gcloud-python's @base.Deprecate(is_removed=True) keeps a command in the
// tree but hides it, prefixes its help with "(REMOVED)" and the error
// message, and makes it fail with that message once its arguments have
// parsed (a removed group fails in its Filter, before any command under it
// runs).

// markRemoved applies @base.Deprecate(is_removed=True, error=msg) to c: c and
// the commands under it are hidden, c's help carries the "(REMOVED)" notice,
// and every leaf command under it (or c itself, if it is a leaf) fails with
// msg, printed as is, after argument parsing. The leaves need no RunE of
// their own.
func markRemoved(c *cobra.Command, msg string) {
	desc := c.Long
	if desc == "" {
		desc = c.Short
	}
	c.Short = "(REMOVED) " + c.Short
	c.Long = "(REMOVED) " + msg + "\n\n" + desc
	var wrap func(*cobra.Command)
	wrap = func(cmd *cobra.Command) {
		cmd.Hidden = true
		if !cmd.HasSubCommands() {
			cmd.Run = nil
			cmd.RunE = func(*cobra.Command, []string) error { return &verbatimError{msg: msg} }
		}
		for _, sub := range cmd.Commands() {
			wrap(sub)
		}
	}
	wrap(c)
}
