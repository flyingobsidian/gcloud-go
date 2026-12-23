package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/flyingobsidian/gcloud-go/internal/gcp"
	"google.golang.org/api/googleapi"
	su "google.golang.org/api/serviceusage/v1"
)

// --- gcloud "prompt to enable disabled API" flow (#1856) ---
//
// gcloud-python detects the "API has not been used ... before or it is
// disabled" error emitted by Service Usage on the first request against a
// project + API pair, prompts the caller, and — on confirmation — enables
// the API and reruns the failing command. gcloud-go plumbs the equivalent
// flow through Main: after the command fails, invocation.offerEnableAPI is
// consulted; if it returns true, Main runs the same command again against
// the now-enabled API. Only the CLI does this: an embedder must not change
// project settings as a side effect.
//
// The prompt is suppressed when stdin is not a terminal or when --quiet is
// set, matching Python's behaviour. A failure during the enable request or
// operation wait replaces the original error, as in gcloud-python.

// apiNotEnabledFromMessage extracts the API service name from the classic
// Service Usage message:
//
//	Cloud Spanner API has not been used in project X before or it is
//	disabled. Enable it by visiting
//	https://console.developers.google.com/apis/api/spanner.googleapis.com/overview?project=X
//	then retry.
//
// The presence of the ".../apis/api/<service>/overview" URL fragment is used
// as the anchor rather than parsing english prose, so future wording
// tweaks that keep the URL intact still resolve.
var apiNotEnabledURLRE = regexp.MustCompile(`/apis/api/([a-z0-9\-.]+)/overview`)

// apiNotEnabledService returns the API service name (e.g. "spanner.googleapis.com")
// referenced by an "API has not been used" error, or "" if err is not that
// error. It walks the googleapi.Error details for a SERVICE_DISABLED
// ErrorInfo first (structured) and falls back to matching the Enable-URL
// substring on the human-readable message.
func apiNotEnabledService(err error) string {
	var gerr *googleapi.Error
	if !errors.As(err, &gerr) {
		return ""
	}
	if gerr.Code != 403 {
		return ""
	}
	// Structured detail: {"@type": ".../ErrorInfo", "reason":
	// "SERVICE_DISABLED", "metadata": {"service": "spanner.googleapis.com"}}.
	for _, d := range gerr.Details {
		m, ok := d.(map[string]any)
		if !ok {
			continue
		}
		if reason, _ := m["reason"].(string); reason != "SERVICE_DISABLED" {
			continue
		}
		md, ok := m["metadata"].(map[string]any)
		if !ok {
			continue
		}
		if service, _ := md["service"].(string); service != "" {
			return service
		}
	}
	// Fallback: parse the "Enable it by visiting …/apis/api/<service>/overview"
	// URL. Guarded on "not been used" so unrelated 403s don't leak through.
	if !strings.Contains(gerr.Message, "not been used in project") &&
		!strings.Contains(gerr.Message, "has not been used") {
		return ""
	}
	if m := apiNotEnabledURLRE.FindStringSubmatch(gerr.Message); len(m) == 2 {
		return m[1]
	}
	return ""
}

// confirm asks the user for confirmation on w with the given text and
// default, reading the answer from r. When ask is false (--quiet, or stdin
// is not a terminal) it returns dflt without prompting. The prompt matches
// Python gcloud's `(y/N)?` style, so `(y/N)` when the default is No and
// `(Y/n)` when the default is Yes.
func confirm(r io.Reader, w io.Writer, ask bool, text string, dflt bool) bool {
	if !ask {
		return dflt
	}
	hint := "(y/N)?"
	if dflt {
		hint = "(Y/n)?"
	}
	fmt.Fprintf(w, "%s %s ", text, hint)
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil {
		return dflt
	}
	line = strings.TrimSpace(strings.ToLower(line))
	if line == "" {
		return dflt
	}
	return line == "y" || line == "yes"
}

// enableAPIAndWait enables service on project using Service Usage, as
// gcloud-python's enable_api.EnableService does: it reports progress on w,
// then polls the operation (services_util.WaitOperation, which first polls
// after interval) and fails as services_util.PrintOperation does.
func enableAPIAndWait(ctx context.Context, w io.Writer, clients *gcp.Clients, project, service string, interval time.Duration) error {
	fmt.Fprintf(w, "Enabling service [%s] on project [%s]...\n", service, project)
	svc, err := clients.ServiceUsage(ctx)
	if err != nil {
		return fmt.Errorf("service usage client: %w", err)
	}
	op, err := svc.Services.Enable(serviceResourceName(project, service),
		&su.EnableServiceRequest{}).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("enabling %s: %w", service, err)
	}
	if op.Done {
		return nil
	}
	op, err = waitServiceUsageOperation(ctx, svc, op.Name, interval)
	if err != nil {
		return err
	}
	if op.Error != nil {
		return verbatimErrorf("The operation \"%s\" resulted in a failure \"%s\".\nDetails: \"%s\".",
			op.Name, op.Error.Message, apitoolsDetailsRepr(op.Error.Details))
	}
	fmt.Fprintf(w, "Operation \"%s\" finished successfully.\n", op.Name)
	return nil
}

// waitServiceUsageOperation is services_util.WaitOperation: it polls the
// operation name at once, then after interval, growing 1.1 times each poll up
// to 10s, for at most 30 minutes.
func waitServiceUsageOperation(ctx context.Context, svc *su.Service, name string, interval time.Duration) (*su.Operation, error) {
	deadline := time.Now().Add(30 * time.Minute)
	for {
		op, err := svc.Operations.Get(name).Context(ctx).Do()
		if err != nil {
			return nil, fmt.Errorf("polling enable operation: %w", err)
		}
		if op.Done {
			return op, nil
		}
		if time.Now().Add(interval).After(deadline) {
			return nil, verbatimErrorf("Timed out while waiting for operation %s. Note that the operation is still pending.", name)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(interval):
		}
		interval = min(time.Duration(float64(interval)*1.1), 10*time.Second)
	}
}

// offerEnableAPI inspects err for a Service Usage "API not enabled" signal,
// asks the user (respecting --quiet and interactive tty) and enables the API
// on the current project. It returns true when the caller should run the
// failing command again; on false with a nil error the caller reports err as
// usual (the "no" and non-interactive paths). A failure to enable the API is
// returned as the command's error, as gcloud-python raises it.
func (inv *invocation) offerEnableAPI(ctx context.Context, err error) (bool, error) {
	service := apiNotEnabledService(err)
	if service == "" {
		return false, nil
	}
	project, perr := inv.projectOrEmpty()
	if perr != nil || project == "" {
		return false, nil
	}
	msg := fmt.Sprintf("API [%s] not enabled on project [%s]. Would you like to enable and retry (this will take a few minutes)?",
		service, project)
	if !inv.confirm(msg, false) {
		return false, nil
	}
	if enErr := enableAPIAndWait(ctx, inv.stderr, inv.clients(), project, service, 2*time.Second); enErr != nil {
		return false, enErr
	}
	return true, nil
}
