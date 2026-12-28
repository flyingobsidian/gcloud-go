package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/cobra"
	sqladmin "google.golang.org/api/sqladmin/v1"
)

// --- Cloud SQL commands the vendored sqladmin/v1 client can't express (#2168) ---
//
// `sql ssl customer-managed-certs` and `sql instances reconcile-networking`
// (gcloud-python 592.0.0) call methods that google.golang.org/api's sqladmin
// client doesn't have yet, so they use raw REST on the v1beta4 paths
// gcloud-python uses. Their operations are polled with the v1 client.

// sqlRESTClient returns a REST client for gcloud-python's Cloud SQL Admin
// API (v1beta4) at the api_endpoint_overrides/sql property, else
// https://sqladmin.googleapis.com/.
func (s *sqlCmds) sqlRESTClient() (*restClient, error) {
	base, err := s.inv.env.Property("api_endpoint_overrides", "sql")
	if err != nil {
		return nil, err
	}
	if base == "" {
		base = "https://sqladmin.googleapis.com/"
	}
	return s.inv.restClient(strings.TrimRight(base, "/") + "/sql/v1beta4"), nil
}

// sqlRESTCmds holds one invocation's flag values for these commands.
type sqlRESTCmds struct {
	s *sqlCmds

	instance, format                                    string
	async, pscDNS, force, allowMissing                  bool
	networks                                            []string
	intent, serverCAFile, clientCertFile, clientKeyFile string
	primaryDNS, primaryIPv4, updateMask                 string
}

func (s *sqlCmds) registerSQLREST() {
	r := &sqlRESTCmds{s: s}
	instance := func(c *cobra.Command) {
		c.Flags().StringVarP(&r.instance, "instance", "i", "", "Cloud SQL instance ID.")
		_ = c.MarkFlagRequired("instance")
	}
	common := func(c *cobra.Command) {
		c.Flags().StringVar(&r.format, "format", "", "Output format")
	}
	async := func(c *cobra.Command) {
		c.Flags().BoolVar(&r.async, "async", false, "Return immediately, without waiting for the operation in progress to complete.")
	}

	reconcile := &cobra.Command{
		Use: "reconcile-networking INSTANCE", Short: "Reconciles network infrastructure for a Cloud SQL instance",
		Args: cobra.ExactArgs(1), RunE: r.runReconcileNetworking,
	}
	common(reconcile)
	async(reconcile)
	reconcile.Flags().BoolVar(&r.pscDNS, "psc-dns", false,
		"Reconciles the instance's Private Service Connect (PSC) DNS records. If the DNS zones or records associated with the PSC endpoints are missing or incorrect, they will be recreated or updated.")
	reconcile.Flags().BoolVar(&r.force, "force", false,
		"Forces service connection mapping disablement and enablement during PSC networking reconciliation.")
	reconcile.Flags().StringSliceVar(&r.networks, "networks", nil,
		"List of specific consumer VPC networks to reconcile, specified as full resource paths (e.g. `projects/my-consumer-project/global/networks/prod-vpc`).")
	s.sqlInstancesCmd.AddCommand(reconcile)

	certs := &cobra.Command{
		Use:   "customer-managed-certs",
		Short: "Provide commands for managing customer managed certificates of Cloud SQL instances",
	}
	list := &cobra.Command{
		Use: "list", Short: "List all customer managed certificate bundles for a Cloud SQL instance",
		Args: cobra.NoArgs, RunE: r.runCertsList,
	}
	del := &cobra.Command{
		Use: "delete BUNDLE", Short: "Delete a customer managed certificate bundle for a Cloud SQL instance",
		Args: cobra.ExactArgs(1), RunE: r.runCertsDelete,
	}
	update := &cobra.Command{
		Use: "update BUNDLE", Short: "Create or update a customer managed certificate bundle for a Cloud SQL instance",
		Args: cobra.ExactArgs(1), RunE: r.runCertsUpdate,
	}
	for _, c := range []*cobra.Command{list, del, update} {
		instance(c)
		common(c)
	}
	async(del)
	async(update)
	f := update.Flags()
	f.StringVar(&r.intent, "intent", "PG_LOGICAL", "Intent for the customer managed certificate bundle configuration. PG_LOGICAL is the only choice.")
	f.StringVar(&r.serverCAFile, "server-ca-file", "", "Path to a PEM-encoded file containing the peer server CA certificate.")
	f.StringVar(&r.clientCertFile, "client-cert-file", "", "Path to a PEM-encoded file containing the peer client certificate.")
	f.StringVar(&r.clientKeyFile, "client-key-file", "", "Path to a PEM-encoded file containing the peer client private key.")
	f.StringVar(&r.primaryDNS, "primary-dns", "", "DNS name associated with the primary instance in a replication topology.")
	f.StringVar(&r.primaryIPv4, "primary-ipv4-address", "", "IPv4 address for the primary DNS name.")
	f.BoolVar(&r.allowMissing, "allow-missing", false,
		"If set, and the customer managed certificate bundle configuration is not found, a new one is created. In this situation, `--update-mask` is ignored.")
	f.StringVar(&r.updateMask, "update-mask", "",
		"Comma-separated list of fields to be updated. Allowed values include: `*`, `intent`, `primary_dns_record`, `primary_dns_record.dns`, `primary_dns_record.ipv4_address`, and `customer_managed_certificates`.")
	certs.AddCommand(del, list, update)
	s.sqlSSLCmd.AddCommand(certs)
}

// do makes one v1beta4 REST call (see sqlRESTClient).
func (r *sqlRESTCmds) do(cmd *cobra.Command, method, path string, body, out any) error {
	c, err := r.s.sqlRESTClient()
	if err != nil {
		return err
	}
	return c.do(cmd.Context(), method, path, nil, body, out)
}

// instancePath returns projects/P/instances/I for instance.
func (r *sqlRESTCmds) instancePath(instance string) (string, string, error) {
	if strings.Contains(instance, ":") {
		parts := strings.Split(instance, ":")
		proj, inst := parts[0], parts[len(parts)-1]
		return "", "", fmt.Errorf("Instance names cannot contain the ':' character. If you meant to indicate the\n"+
			"project for [%s], use only '%s' for the argument, and either add\n"+
			"'--project %s' to the command line or first run\n  $ gcloud config set project %s\n", inst, inst, proj, proj)
	}
	project, err := r.s.inv.project()
	if err != nil {
		return "", "", err
	}
	return project, fmt.Sprintf("/projects/%s/instances/%s", project, instance), nil
}

// finish handles a Cloud SQL operation returned by a REST call: with --async
// it prints the operation (fetched again, as gcloud-python does), otherwise
// it waits with gcloud's "<progress>...done." line.
func (r *sqlRESTCmds) finish(cmd *cobra.Command, project string, raw json.RawMessage, progress string) (bool, error) {
	var op sqladmin.Operation
	if err := json.Unmarshal(raw, &op); err != nil {
		return false, fmt.Errorf("unmarshaling operation: %w", err)
	}
	ctx := cmd.Context()
	svc, err := r.s.sqlService(ctx)
	if err != nil {
		return false, err
	}
	if r.async {
		got, err := svc.Operations.Get(project, op.Name).Context(ctx).Do()
		if err != nil {
			return false, err
		}
		return false, emitFormattedTo(r.s.inv.stdout, got, r.format)
	}
	return true, sqlWaitOpProgress(ctx, r.s.inv.stderr, svc, project, &op, progress)
}

func (r *sqlRESTCmds) runReconcileNetworking(cmd *cobra.Command, args []string) error {
	project, inst, err := r.instancePath(args[0])
	if err != nil {
		return err
	}
	if !r.pscDNS {
		return errors.New("Invalid value for [--psc-dns]: Must specify --psc-dns to reconcile PSC DNS records.")
	}
	networks := r.networks
	if networks == nil {
		networks = []string{}
	}
	body := map[string]any{"pscDns": map[string]any{"force": r.force, "networks": networks}}
	var raw json.RawMessage
	if err := r.do(cmd, http.MethodPost, inst+":reconcileNetworking", body, &raw); err != nil {
		return err
	}
	_, err = r.finish(cmd, project, raw, "Reconciling Cloud SQL instance networking")
	return err
}

func (r *sqlRESTCmds) runCertsList(cmd *cobra.Command, args []string) error {
	_, inst, err := r.instancePath(r.instance)
	if err != nil {
		return err
	}
	var resp struct {
		CustomerManagedCertificates []map[string]any `json:"customerManagedCertificates"`
	}
	if err := r.do(cmd, http.MethodGet, inst+"/customerManagedCertificates", nil, &resp); err != nil {
		return err
	}
	all := resp.CustomerManagedCertificates
	if all == nil {
		all = []map[string]any{}
	}
	if r.format != "" {
		return emitFormattedTo(r.s.inv.stdout, all, r.format)
	}
	return emitSQLCustomerCertsTable(r.s.inv.stdout, r.s.inv.stderr, all)
}

// emitSQLCustomerCertsTable prints gcloud-python's
// CUSTOMER_MANAGED_CERTS_FORMAT table: BUNDLE, INTENT, PRIMARY_DNS,
// PRIMARY_IPV4_ADDRESS and FILE_PATHS (the certificates' filePath values
// joined by commas).
func emitSQLCustomerCertsTable(w, errW io.Writer, configs []map[string]any) error {
	if len(configs) == 0 {
		fmt.Fprintln(errW, "Listed 0 items.")
		return nil
	}
	str := func(m map[string]any, k string) string {
		v, _ := m[k].(string)
		return v
	}
	rows := make([]map[string]any, 0, len(configs))
	for _, c := range configs {
		dns, _ := c["primaryDnsRecord"].(map[string]any)
		var paths []string
		certs, _ := c["customerManagedCertificates"].([]any)
		for _, cert := range certs {
			if m, ok := cert.(map[string]any); ok {
				if p := str(m, "filePath"); p != "" {
					paths = append(paths, p)
				}
			}
		}
		rows = append(rows, map[string]any{
			"bundle":             str(c, "bundle"),
			"intent":             str(c, "intent"),
			"primaryDns":         str(dns, "dns"),
			"primaryIpv4Address": str(dns, "ipv4Address"),
			"filePaths":          strings.Join(paths, ","),
		})
	}
	return emitFormattedTo(w, rows, "table(bundle,intent,primaryDns,primaryIpv4Address,filePaths)")
}

func (r *sqlRESTCmds) runCertsDelete(cmd *cobra.Command, args []string) error {
	project, inst, err := r.instancePath(r.instance)
	if err != nil {
		return err
	}
	msg := fmt.Sprintf("Customer managed certificate bundle [%s] will be deleted.", args[0])
	if err := r.s.inv.promptContinue(msg, ""); err != nil {
		return err
	}
	var raw json.RawMessage
	if err := r.do(cmd, http.MethodDelete, inst+"/customerManagedCertificates/"+url.PathEscape(args[0]), nil, &raw); err != nil {
		return err
	}
	waited, err := r.finish(cmd, project, raw, "Deleting customer managed certificate")
	if err == nil && waited {
		fmt.Fprintf(r.s.inv.stderr, "Deleted customer managed certificate bundle [%s].\n", args[0])
	}
	return err
}

// sqlCertTypes returns the certificate type for each update file flag, in
// gcloud-python's order.
func sqlCertTypes() []string {
	return []string{
		"CERTIFICATE_TYPE_PEER_SERVER_CA",
		"CERTIFICATE_TYPE_PEER_CLIENT_CERTIFICATE",
		"CERTIFICATE_TYPE_PEER_CLIENT_KEY",
	}
}

// sqlCustomerCertsUpdateBody builds the UpdateCustomerManagedCertificateRequest
// as gcloud-python's update does. File contents are []byte, so they encode as
// base64 (the API's bytes type).
func (r *sqlRESTCmds) sqlCustomerCertsUpdateBody(cmd *cobra.Command) (map[string]any, error) {
	certs := []map[string]any{}
	for i, file := range []string{r.serverCAFile, r.clientCertFile, r.clientKeyFile} {
		if file == "" {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("unable to read [%s]: %v", file, err)
		}
		certs = append(certs, map[string]any{"certificateType": sqlCertTypes()[i], "content": data})
	}
	config := map[string]any{"customerManagedCertificates": certs}
	if r.intent != "" {
		config["intent"] = r.intent
	}
	dnsSet, ipSet := cmd.Flags().Changed("primary-dns"), cmd.Flags().Changed("primary-ipv4-address")
	if dnsSet || ipSet {
		dns := map[string]any{}
		if dnsSet {
			dns["dns"] = r.primaryDNS
		}
		if ipSet {
			dns["ipv4Address"] = r.primaryIPv4
		}
		config["primaryDnsRecord"] = dns
	}
	body := map[string]any{"customerManagedCertificateConfig": config}
	if r.allowMissing {
		body["allowMissing"] = true
	}
	if r.updateMask != "" {
		body["updateMask"] = r.updateMask
	}
	return body, nil
}

func (r *sqlRESTCmds) runCertsUpdate(cmd *cobra.Command, args []string) error {
	if r.intent != "PG_LOGICAL" {
		return fmt.Errorf("argument --intent: Invalid choice: '%s'.\n\nValid choices are [PG_LOGICAL].", r.intent)
	}
	project, inst, err := r.instancePath(r.instance)
	if err != nil {
		return err
	}
	body, err := r.sqlCustomerCertsUpdateBody(cmd)
	if err != nil {
		return err
	}
	var raw json.RawMessage
	if err := r.do(cmd, http.MethodPatch, inst+"/customerManagedCertificates/"+url.PathEscape(args[0]), body, &raw); err != nil {
		return err
	}
	waited, err := r.finish(cmd, project, raw, "Updating customer managed certificate")
	if err == nil && waited {
		fmt.Fprintf(r.s.inv.stderr, "Updated customer managed certificate bundle [%s].\n", args[0])
	}
	return err
}
