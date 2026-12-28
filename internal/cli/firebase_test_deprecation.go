package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// --- firebase test deprecation (#2183) ---
//
// gcloud-python 592.0.0 marks the `firebase test` group with
// @base.Deprecate(is_removed=False, ...): every command under it logs the
// warning below before it runs, and the group help starts with
// "(DEPRECATED)" followed by the warning.

const firebaseTestDeprecationWarning = "Firebase Test Lab is deprecated and will be fully shut down on" +
	" September 30, 2027. To maintain your testing workflows, you can" +
	" migrate to the Developer Device Platform on Google Cloud. See the" +
	" Developer Device Platform Migration Guide" +
	" (https://docs.cloud.google.com/developer-device-platform/device-run/migrate)" +
	" and FAQ" +
	" (https://docs.cloud.google.com/developer-device-platform/troubleshooting)" +
	" for more details."

// deprecateFirebaseTest marks the `firebase test` group as deprecated and
// makes every runnable command under it print the deprecation warning first.
func (s *firebaseCmds) deprecateFirebaseTest() {
	g := s.firebaseTestCmd
	g.Short = "(DEPRECATED) Interact with Firebase Test Lab"
	g.Long = "(DEPRECATED) Interact with Firebase Test Lab.\n\n" +
		firebaseTestDeprecationWarning + "\n\n" +
		"Explore devices and OS versions available as test targets, run tests, monitor\n" +
		"test progress, and view detailed test results in the Firebase console."
	var wrap func(c *cobra.Command)
	wrap = func(c *cobra.Command) {
		if run := c.RunE; run != nil {
			c.RunE = func(cmd *cobra.Command, args []string) error {
				s.inv.logWarning(firebaseTestDeprecationWarning)
				return run(cmd, args)
			}
		}
		for _, sub := range c.Commands() {
			wrap(sub)
		}
	}
	wrap(g)
}

// logWarning prints msg to stderr as gcloud's log.warning does, unless
// --verbosity is above warning.
func (inv *invocation) logWarning(msg string) {
	switch strings.ToLower(inv.flags.verbosity) {
	case "error", "critical", "none":
		return
	}
	fmt.Fprintf(inv.stderr, "WARNING: %s\n", msg)
}
