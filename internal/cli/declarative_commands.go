package cli

import (
	_ "embed"
	"strings"

	"github.com/spf13/cobra"
)

// declarativeAsyncCommandsText lists, one per line, the gcloud-python
// command paths (without "gcloud" and the release track) that are
// declarative YAML commands with an async section. Those wait with
// yaml_command_translator.AsyncOperationPoller, which reports a failed
// operation as waiter.OperationError(SerializeError(error)): the error
// Status as indented JSON, with no details appended. Hand-written commands
// wait with waiter.CloudOperationPoller, which reports the error message and
// its details. TestDeclarativeAsyncCommands regenerates the list from the
// reference SDK's surface.
//
//go:embed declarative_async_commands.txt
var declarativeAsyncCommandsText string

// isDeclarativeAsyncCommand reports whether cmd is a declarative YAML
// command with an async section in gcloud-python.
func isDeclarativeAsyncCommand(cmd *cobra.Command) bool {
	if cmd == nil {
		return false
	}
	parts := strings.Fields(cmd.CommandPath())
	if len(parts) > 0 {
		parts = parts[1:] // "gcloud"
	}
	if len(parts) > 0 {
		switch parts[0] {
		case "alpha", "beta", "preview":
			parts = parts[1:]
		}
	}
	if len(parts) == 0 {
		return false
	}
	return strings.Contains("\n"+declarativeAsyncCommandsText, "\n"+strings.Join(parts, " ")+"\n")
}
