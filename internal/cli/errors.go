package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"google.golang.org/api/googleapi"
)

// verbatimError is an error whose message gcloud-python prints exactly as
// is: formatCLIError adds no trailing period and no authentication sentence.
type verbatimError struct {
	msg string
}

func (e *verbatimError) Error() string { return e.msg }

// verbatimErrorf returns a verbatimError with the message
// fmt.Sprintf(format, args...).
func verbatimErrorf(format string, args ...any) error {
	return &verbatimError{msg: fmt.Sprintf(format, args...)}
}

// logResourceFailure writes gcloud-python's log message for a failed
// operation (such as "delete") on resource of kind (log._PrintResourceChange
// with failed): "ERROR: Failed to OPERATION KIND [RESOURCE]: FAILED", ending
// with a period.
func logResourceFailure(w io.Writer, operation, kind, resource, failed string) {
	msg := "Failed to " + operation + " " + kind + " [" + resource + "]: " + failed
	if !strings.HasSuffix(msg, ".") {
		msg += "."
	}
	fmt.Fprintln(w, "ERROR: "+msg)
}

// formatCLIError is FormatCLIError with the trailing authentication sentence
// (see authContextMessage) given as authContext; "" omits it. The error's
// details (see error_details.go) follow, parsed as core/parse_error_details
// does when parseDetails is set.
func formatCLIError(cmd *cobra.Command, err error, authContext string, parseDetails bool) string {
	prefix := "ERROR: (" + commandDottedPath(cmd) + ") "

	// A failed operation prints its message as is, then its details on
	// the next lines, as calliope's _LogKnownError does for an
	// OperationError with an error_status. A declarative command's
	// OperationError is the error Status as JSON instead.
	var opErr *operationError
	if errors.As(err, &opErr) {
		if isDeclarativeAsyncCommand(cmd) && opErr.status != nil {
			return prefix + pySerializeError(opErr.status)
		}
		msg := prefix + err.Error()
		if details := formatStatusDetails(opErr.status, parseDetails); details != "" {
			msg += "\n" + details
		}
		return msg
	}

	// gcloud-python prints most errors' messages as is; only gcloud-go's
	// own messages get the trailing period below.
	var vErr *verbatimError
	if errors.As(err, &vErr) {
		return prefix + err.Error()
	}

	var status, message, details string
	var apiErr *googleapi.Error
	if errors.As(err, &apiErr) {
		status = httpStatusName(apiErr.Code)
		message = strings.TrimSuffix(apiErr.Message, ".")
		details = httpErrorDetails(apiErr.Body, parseDetails)
	} else {
		message = strings.TrimSuffix(err.Error(), ".")
	}

	var b strings.Builder
	if status != "" {
		b.WriteString(status)
		b.WriteString(": ")
	}
	b.WriteString(message)
	b.WriteByte('.')

	if authContext != "" {
		b.WriteByte(' ')
		b.WriteString(authContext)
	}
	if apiErr == nil {
		return prefix + b.String()
	}
	// HttpException expands its whole formatted message (see pyExpand).
	b.WriteString(details)
	return prefix + pyExpand(b.String())
}

// commandDottedPath converts a cobra command chain like "gcloud secrets delete"
// into the dotted form used by gcloud diagnostics ("gcloud.secrets.delete").
// A nil command produces "gcloud".
func commandDottedPath(cmd *cobra.Command) string {
	if cmd == nil {
		return "gcloud"
	}
	return strings.ReplaceAll(cmd.CommandPath(), " ", ".")
}

// httpStatusName returns the canonical gRPC status name for the given HTTP
// status code (e.g. 404 → "NOT_FOUND"), matching the values that appear in
// gcloud's error output. Unknown codes yield an empty string, which suppresses
// the STATUS: prefix in the rendered message.
func httpStatusName(code int) string {
	switch code {
	case 400:
		return "INVALID_ARGUMENT"
	case 401:
		return "UNAUTHENTICATED"
	case 403:
		return "PERMISSION_DENIED"
	case 404:
		return "NOT_FOUND"
	case 409:
		return "ALREADY_EXISTS"
	case 412:
		return "FAILED_PRECONDITION"
	case 429:
		return "RESOURCE_EXHAUSTED"
	case 499:
		return "CANCELLED"
	case 500:
		return "INTERNAL"
	case 501:
		return "NOT_IMPLEMENTED"
	case 503:
		return "UNAVAILABLE"
	case 504:
		return "DEADLINE_EXCEEDED"
	}
	return ""
}

// authContext returns the authentication sentence for credentials read from
// the file credFile (when not "") as account, or for the stored credentials
// of account.
func authContext(credFile, account string) string {
	if credFile != "" {
		if account == "" {
			account = "the service account"
		}
		return fmt.Sprintf(
			"This command is authenticated as %s using the credentials in %s, specified by the [auth/credential_file_override] property.",
			account, credFile,
		)
	}
	if account != "" {
		return fmt.Sprintf(
			"This command is authenticated as %s which is the active account specified by the [core/account] property.",
			account,
		)
	}
	return ""
}

// formatError is FormatCLIError for an error from a command run by inv: the
// authentication sentence describes inv's account and environment.
func (inv *invocation) formatError(cmd *cobra.Command, err error) string {
	account := inv.flags.account
	if account == "" {
		if props, perr := inv.properties(); perr == nil {
			account = props.Core.Account
		}
	}
	return formatCLIError(cmd, err, authContext(inv.env.Getenv("GOOGLE_APPLICATION_CREDENTIALS"), account), inv.parseErrorDetails())
}
