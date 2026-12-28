package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	sqladmin "google.golang.org/api/sqladmin/v1"
)

// --- sql instances create|patch --msdtc-enabled / --msdtc-rpc-auth-mode
// (GA in gcloud-python 594.0.0) and patch --skip-precheck (#2168) ---
//
// The vendored sqladmin/v1 Settings has no msdtcEnabled / msdtcRpcAuthMode,
// so when either flag is set the instance is sent with raw REST (v1beta4,
// as gcloud-python does) with the two settings merged into the body.

// sqlMsdtcRpcAuthModes returns the --msdtc-rpc-auth-mode choices.
func sqlMsdtcRpcAuthModes() []string {
	return []string{"allow-only-secure-rpc-calls", "fallback-to-unsecure-rpc-if-necessary", "turn-off-rpc-security"}
}

// addSQLMsdtcFlags adds --[no-]msdtc-enabled and --msdtc-rpc-auth-mode to c.
func (s *sqlCmds) addSQLMsdtcFlags(c *cobra.Command) {
	c.Flags().BoolVar(&s.flagSQLMsdtcEnabled, "msdtc-enabled", false,
		"Enable/Disable Microsoft Distributed Transaction Coordinator (MSDTC) for SQL Server instances. MSDTC is only supported on Private Services Access (PSA) instances and opens TCP ports 135 and 51999 in the VPC. Enabling or disabling MSDTC restarts SQL Server. Use --no-msdtc-enabled to disable.")
	c.Flags().Bool("no-msdtc-enabled", false, "Disable MSDTC")
	c.Flags().StringVar(&s.flagSQLMsdtcRpcAuthMode, "msdtc-rpc-auth-mode", "",
		"RPC authentication mode for Microsoft Distributed Transaction Coordinator (MSDTC) for SQL Server instances. MSDTC_RPC_AUTH_MODE must be one of: "+strings.Join(sqlMsdtcRpcAuthModes(), ", ")+".")
}

// sqlMsdtcSettings returns the msdtc settings the flags set (nil for none),
// validating the choice and printing gcloud-python's warning for
// turn-off-rpc-security.
func (s *sqlCmds) sqlMsdtcSettings(cmd *cobra.Command) (map[string]any, error) {
	settings := map[string]any{}
	if cmd.Flags().Changed("no-msdtc-enabled") {
		settings["msdtcEnabled"] = false
	} else if cmd.Flags().Changed("msdtc-enabled") {
		settings["msdtcEnabled"] = s.flagSQLMsdtcEnabled
	}
	if mode := s.flagSQLMsdtcRpcAuthMode; cmd.Flags().Changed("msdtc-rpc-auth-mode") {
		if !slices.Contains(sqlMsdtcRpcAuthModes(), mode) {
			return nil, fmt.Errorf("argument --msdtc-rpc-auth-mode: Invalid choice: '%s'.\n\nValid choices are [%s].",
				mode, strings.Join(sqlMsdtcRpcAuthModes(), ", "))
		}
		settings["msdtcRpcAuthMode"] = strings.ToUpper(strings.ReplaceAll(mode, "-", "_"))
		if mode == "turn-off-rpc-security" {
			fmt.Fprintln(s.inv.stderr, "WARNING: With --msdtc-rpc-auth-mode=turn-off-rpc-security, MSDTC accepts RPC "+
				"calls without verifying the identity of the caller, so any client that "+
				"can reach the instance can send MSDTC RPC calls to it. Use this mode "+
				"only on a trusted network, and use VPC firewall rules to limit which "+
				"clients can reach TCP ports 135 and 51999 on the instance.")
		}
	}
	if len(settings) == 0 {
		return nil, nil
	}
	return settings, nil
}

// sqlInstanceBodyWith returns inst as a JSON object with extra merged into
// its settings.
func sqlInstanceBodyWith(inst *sqladmin.DatabaseInstance, extra map[string]any) (map[string]any, error) {
	data, err := json.Marshal(inst)
	if err != nil {
		return nil, err
	}
	var body map[string]any
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, err
	}
	settings, _ := body["settings"].(map[string]any)
	if settings == nil {
		settings = map[string]any{}
	}
	for k, v := range extra {
		settings[k] = v
	}
	body["settings"] = settings
	return body, nil
}

// sqlSendInstanceREST sends inst (with extra settings) with method to path
// under the v1beta4 endpoint and returns the operation.
func (s *sqlCmds) sqlSendInstanceREST(ctx context.Context, method, path string, inst *sqladmin.DatabaseInstance, extra map[string]any) (*sqladmin.Operation, error) {
	body, err := sqlInstanceBodyWith(inst, extra)
	if err != nil {
		return nil, err
	}
	c, err := s.sqlRESTClient()
	if err != nil {
		return nil, err
	}
	var op sqladmin.Operation
	if err := c.do(ctx, method, path, nil, body, &op); err != nil {
		return nil, err
	}
	return &op, nil
}

// sqlPatchInstanceREST patches instance in project through REST.
func (s *sqlCmds) sqlPatchInstanceREST(ctx context.Context, project, instance string, inst *sqladmin.DatabaseInstance, extra map[string]any) (*sqladmin.Operation, error) {
	return s.sqlSendInstanceREST(ctx, http.MethodPatch, fmt.Sprintf("/projects/%s/instances/%s", project, instance), inst, extra)
}

// sqlInsertInstanceREST creates inst in project through REST.
func (s *sqlCmds) sqlInsertInstanceREST(ctx context.Context, project string, inst *sqladmin.DatabaseInstance, extra map[string]any) (*sqladmin.Operation, error) {
	return s.sqlSendInstanceREST(ctx, http.MethodPost, fmt.Sprintf("/projects/%s/instances", project), inst, extra)
}

// sqlPatchRestartPrompt is gcloud-python's confirmation for a patch that
// restarts the instance (here, changing msdtcEnabled).
const sqlPatchRestartPrompt = "WARNING: This patch modifies a value that requires your instance to be restarted. " +
	"Submitting this patch will immediately restart your instance if it's running."
