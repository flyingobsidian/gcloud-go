package cli

import (
	"github.com/spf13/cobra"
)

// --- gcloud notebooks (#365) ---
//
// Cloud AI Platform Notebooks (`gcloud notebooks`) is served by the
// notebooks.googleapis.com API. gcloud-python 595.0.0 removed the
// environments, instances and runtimes groups (Notebooks API v1 reached end
// of life), leaving only `locations list`.

// notebooksCmds holds the commands and flag values of one invocation's "notebooks"
// command group, so invocations don't share state (#2070).
type notebooksCmds struct {
	inv *invocation

	notebooksCmd             *cobra.Command
	notebooksLocCmd          *cobra.Command
	flagNotebooksLocFormat   string
	flagNotebooksLocPageSize int64
	notebooksLocListCmd      *cobra.Command
}

// newNotebooksCmd returns the "notebooks" command group for inv.
func newNotebooksCmd(inv *invocation) *cobra.Command {
	return newNotebooksCmds(inv).notebooksCmd
}

// newNotebooksCmds builds the "notebooks" command group for inv and returns its state.
func newNotebooksCmds(inv *invocation) *notebooksCmds {
	s := &notebooksCmds{inv: inv}
	s.notebooksCmd = &cobra.Command{Use: "notebooks", Short: "Manage Cloud AI Platform Notebooks"}
	s.notebooksLocCmd = &cobra.Command{Use: "locations", Short: "View notebook locations"}
	s.notebooksLocListCmd = &cobra.Command{
		Use: "list", Short: "List notebook locations for the current project",
		Args: cobra.NoArgs, RunE: s.runNotebooksLocList,
	}
	s.initNotebooksLocations()
	return s
}
