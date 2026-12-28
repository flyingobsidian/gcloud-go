package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	oracledatabase "google.golang.org/api/oracledatabase/v1"
	"gopkg.in/yaml.v3"
)

// --- gcloud oracle-database commands over raw REST (#2196) ---
//
// gcloud-python 593.0.0 added commands and fields that the vendored
// oracledatabase/v1 client (google.golang.org/api v0.307) doesn't have:
// the Workload Identity Connector (enable-identity-connector,
// disable-identity-connector, identityConnectorDisabled), database
// connections, ODB DNS zones, odb-networks update with
// serviceConnectivityConfig, db-system-compute-performances and
// flex-components. These commands call the REST API directly. They print
// what gcloud-python's declarative commands print: "Create request issued
// for: [ID]", gcloud's "Waiting for operation" line, then the resource.

const odbEndpoint = "https://oracledatabase.googleapis.com/"

// odbRaw calls the Oracle Database API v1 at name (a resource name, with any
// :verb or collection suffix).
func (s *oracleDatabaseCmds) odbRaw(ctx context.Context, method, name string, query url.Values, body, out any) error {
	return s.inv.rawConfigCall(ctx, odbEndpoint, method, "v1/"+name, query, body, out)
}

// odbRawGet returns the resource name as a JSON object.
func (s *oracleDatabaseCmds) odbRawGet(ctx context.Context, name string) (map[string]any, error) {
	var got map[string]any
	if err := s.odbRaw(ctx, http.MethodGet, name, nil, nil, &got); err != nil {
		return nil, err
	}
	return got, nil
}

// odbRawOp sends body with method to name and returns the operation started.
func (s *oracleDatabaseCmds) odbRawOp(ctx context.Context, method, name string, query url.Values, body any) (*oracledatabase.Operation, error) {
	op := &oracledatabase.Operation{}
	if err := s.odbRaw(ctx, method, name, query, body, op); err != nil {
		return nil, err
	}
	return op, nil
}

// odbRawFlags holds one raw command's flag values.
type odbRawFlags struct {
	location, requestID, filter, odbNetwork string
	async                                   bool
	pageSize                                int64
}

func (f *odbRawFlags) addLocation(c *cobra.Command, kind string) {
	c.Flags().StringVar(&f.location, "location", "", "The location id of the "+kind+" resource")
}

func (f *odbRawFlags) addAsync(c *cobra.Command) {
	c.Flags().BoolVar(&f.async, "async", false, "Return immediately, without waiting for the operation in progress to complete")
}

func (f *odbRawFlags) addRequestID(c *cobra.Command) {
	c.Flags().StringVar(&f.requestID, "request-id", "", "An optional ID to identify the request (a UUID)")
}

func (f *odbRawFlags) addListFlags(c *cobra.Command) {
	c.Flags().StringVar(&f.filter, "filter", "", "Server-side filter expression")
	c.Flags().Int64Var(&f.pageSize, "page-size", 0, "Maximum results per page")
}

// query returns the requestId query parameter, plus extra key/value pairs.
func (f *odbRawFlags) query(kv ...string) url.Values {
	q := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		q.Set(kv[i], kv[i+1])
	}
	if f.requestID != "" {
		q.Set("requestId", f.requestID)
	}
	return q
}

// odbFinish prints issued, then either the operation (--async) or, once it
// is done, the result of done.
func (s *oracleDatabaseCmds) odbFinish(ctx context.Context, op *oracledatabase.Operation, async bool, issued string, done func() error) error {
	fmt.Fprintln(s.inv.stderr, issued)
	if async {
		fmt.Fprintf(s.inv.stderr, "Check operation [%s] for status.\n", op.Name)
		return emitFormattedTo(s.inv.stdout, op, s.inv.flags.format)
	}
	svc, err := s.inv.clients().OracleDatabase(ctx)
	if err != nil {
		return err
	}
	if err := s.odbWaitOp(ctx, svc, op); err != nil {
		return err
	}
	return done()
}

// odbFinishGet is odbFinish that prints the resource name when done,
// after logging logDone (if not "").
func (s *oracleDatabaseCmds) odbFinishGet(ctx context.Context, op *oracledatabase.Operation, async bool, issued, name, logDone string) error {
	return s.odbFinish(ctx, op, async, issued, func() error {
		got, err := s.odbRawGet(ctx, name)
		if err != nil {
			return err
		}
		if logDone != "" {
			fmt.Fprintln(s.inv.stderr, logDone)
		}
		return emitFormattedTo(s.inv.stdout, got, s.inv.flags.format)
	})
}

// odbRawResource is a resource type with raw describe/list/delete commands.
type odbRawResource struct {
	kind       string // e.g. databaseConnection
	collection string // e.g. databaseConnections
	listField  string // the list response's field, e.g. databaseConnections
	// parent returns the parent of the collection for f.
	parent func(f *odbRawFlags) (string, error)
}

func (r odbRawResource) arg() string { return strings.ToUpper(camelToSnake(r.kind)) }

func (r odbRawResource) name(f *odbRawFlags, id string) (string, error) {
	if strings.HasPrefix(id, "projects/") {
		return id, nil
	}
	parent, err := r.parent(f)
	if err != nil {
		return "", err
	}
	return parent + "/" + r.collection + "/" + id, nil
}

func (s *oracleDatabaseCmds) newODBRawDescribe(r odbRawResource, scope func(*cobra.Command, *odbRawFlags)) *cobra.Command {
	f := &odbRawFlags{}
	c := &cobra.Command{
		Use: "describe " + r.arg(), Short: "Describe a " + r.kind,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := r.name(f, args[0])
			if err != nil {
				return err
			}
			got, err := s.odbRawGet(cmd.Context(), name)
			if err != nil {
				return fmt.Errorf("describing %s: %w", r.kind, err)
			}
			return emitFormattedTo(s.inv.stdout, got, s.inv.flags.format)
		},
	}
	scope(c, f)
	return c
}

func (s *oracleDatabaseCmds) newODBRawList(r odbRawResource, scope func(*cobra.Command, *odbRawFlags)) *cobra.Command {
	f := &odbRawFlags{}
	c := &cobra.Command{
		Use: "list", Short: "List " + r.kind + " resources",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return s.runODBRawList(cmd.Context(), r, f)
		},
	}
	scope(c, f)
	f.addListFlags(c)
	return c
}

func (s *oracleDatabaseCmds) runODBRawList(ctx context.Context, r odbRawResource, f *odbRawFlags) error {
	parent, err := r.parent(f)
	if err != nil {
		return err
	}
	q := url.Values{}
	if f.filter != "" {
		q.Set("filter", f.filter)
	}
	if f.pageSize > 0 {
		q.Set("pageSize", strconv.FormatInt(f.pageSize, 10))
	}
	all, err := s.inv.rawList(ctx, odbEndpoint, "v1/"+parent+"/"+r.collection, q, r.listField)
	if err != nil {
		return fmt.Errorf("listing %s: %w", r.collection, err)
	}
	return emitFormattedTo(s.inv.stdout, all, s.inv.flags.format)
}

func (s *oracleDatabaseCmds) newODBRawDelete(r odbRawResource, scope func(*cobra.Command, *odbRawFlags)) *cobra.Command {
	f := &odbRawFlags{}
	c := &cobra.Command{
		Use: "delete " + r.arg(), Short: "Delete a " + r.kind,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			name, err := r.name(f, args[0])
			if err != nil {
				return err
			}
			op, err := s.odbRawOp(ctx, http.MethodDelete, name, f.query(), nil)
			if err != nil {
				return fmt.Errorf("deleting %s: %w", r.kind, err)
			}
			id := cdLastSegment(name)
			return s.odbFinish(ctx, op, f.async, "Delete request issued for: ["+id+"]", func() error {
				fmt.Fprintf(s.inv.stderr, "Deleted %s [%s].\n", r.kind, id)
				return nil
			})
		},
	}
	scope(c, f)
	f.addAsync(c)
	f.addRequestID(c)
	return c
}

// odbLocationScope adds --location for a resource directly under a location.
func odbLocationScope(kind string) func(*cobra.Command, *odbRawFlags) {
	return func(c *cobra.Command, f *odbRawFlags) { f.addLocation(c, kind) }
}

func (s *oracleDatabaseCmds) odbLocationParentOf(f *odbRawFlags) (string, error) {
	return s.odbLocationParent(f.location)
}

// --- enable-identity-connector / disable-identity-connector ---

func (s *oracleDatabaseCmds) newODBIdentityConnectorCmd(kind, collection, verb string) *cobra.Command {
	f := &odbRawFlags{}
	action := "enableIdentityConnector"
	if verb == "disable" {
		action = "disableIdentityConnector"
	}
	label := map[string]string{"cloudVmCluster": "Cloud VM Cluster", "exadbVmCluster": "Exadb VM Cluster"}[kind]
	c := &cobra.Command{
		Use:   verb + "-identity-connector " + strings.ToUpper(camelToSnake(kind)),
		Short: strings.ToUpper(verb[:1]) + verb[1:] + " the Workload Identity Connector for a " + label,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			name, err := s.odbResource(f.location, collection, args[0])
			if err != nil {
				return err
			}
			op, err := s.odbRawOp(ctx, http.MethodPost, name+":"+action, nil, map[string]any{})
			if err != nil {
				return fmt.Errorf("%sing identity connector: %w", strings.TrimSuffix(verb, "e"), err)
			}
			return s.odbFinishGet(ctx, op, f.async, "Request issued for: ["+cdLastSegment(name)+"]", name, "")
		},
	}
	f.addLocation(c, kind)
	f.addAsync(c)
	return c
}

// --- database-connections ---

func (s *oracleDatabaseCmds) odbDatabaseConnectionsResource() odbRawResource {
	return odbRawResource{
		kind: "databaseConnection", collection: "databaseConnections", listField: "databaseConnections",
		parent: s.odbLocationParentOf,
	}
}

// odbDBConnFlags holds database-connections create|update flag values.
type odbDBConnFlags struct {
	odbRawFlags
	displayName, username, passwordSecret, walletSecret, odbNetwork, connectionString string
	clearPasswordSecret, clearWalletSecret, clearLabels                               bool
	labels, updateLabels                                                              map[string]string
	removeLabels                                                                      []string
}

func (s *oracleDatabaseCmds) newODBDatabaseConnectionCreate() *cobra.Command {
	r := s.odbDatabaseConnectionsResource()
	f := &odbDBConnFlags{}
	c := &cobra.Command{
		Use: "create DATABASE_CONNECTION", Short: "Create a new DatabaseConnection",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			parent, err := s.odbLocationParent(f.location)
			if err != nil {
				return err
			}
			body := map[string]any{"connectionString": f.connectionString}
			for k, v := range map[string]string{
				"displayName": f.displayName, "username": f.username,
				"passwordSecretVersion": f.passwordSecret, "walletSecretVersion": f.walletSecret,
				"odbNetwork": f.odbNetwork,
			} {
				if v != "" {
					body[k] = v
				}
			}
			if len(f.labels) > 0 {
				body["labels"] = f.labels
			}
			op, err := s.odbRawOp(ctx, http.MethodPost, parent+"/"+r.collection, f.query("databaseConnectionId", args[0]), body)
			if err != nil {
				return fmt.Errorf("creating %s: %w", r.kind, err)
			}
			return s.odbFinishGet(ctx, op, f.async, "Create request issued for: ["+args[0]+"]",
				parent+"/"+r.collection+"/"+args[0], fmt.Sprintf("Created %s [%s].", r.kind, args[0]))
		},
	}
	fl := c.Flags()
	f.addLocation(c, r.kind)
	f.addAsync(c)
	f.addRequestID(c)
	fl.StringVar(&f.displayName, "display-name", "", "The display name for the DatabaseConnection")
	fl.StringVar(&f.username, "username", "", "The username used to connect to the database")
	fl.StringVar(&f.passwordSecret, "password-secret-version", "", "The Secret Manager secret version holding the password (projects/P/secrets/S/versions/V)")
	fl.StringVar(&f.walletSecret, "wallet-secret-version", "", "The Secret Manager secret version holding the base64-encoded Oracle Wallet ZIP file")
	fl.StringVar(&f.odbNetwork, "odb-network", "", "The OdbNetwork used to connect to the database (projects/P/locations/L/odbNetworks/N)")
	fl.StringVar(&f.connectionString, "connection-string", "", "The connection string of the database (required)")
	fl.StringToStringVar(&f.labels, "labels", nil, "List of label KEY=VALUE pairs to add")
	_ = c.MarkFlagRequired("connection-string")
	return c
}

func (s *oracleDatabaseCmds) newODBDatabaseConnectionUpdate() *cobra.Command {
	r := s.odbDatabaseConnectionsResource()
	f := &odbDBConnFlags{}
	c := &cobra.Command{
		Use: "update DATABASE_CONNECTION", Short: "Update a DatabaseConnection",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			changed := cmd.Flags().Changed
			for _, p := range [][2]string{
				{"wallet-secret-version", "clear-wallet-secret-version"},
				{"password-secret-version", "clear-password-secret-version"},
			} {
				if changed(p[0]) && changed(p[1]) {
					return verbatimErrorf("argument --%s: At most one of --%s | --%s can be specified.", p[1], p[1], p[0])
				}
			}
			if err := odbLabelsMutex(changed); err != nil {
				return err
			}
			body := map[string]any{}
			var mask []string
			set := func(flag, field string, clear bool, v string) {
				switch {
				case changed(flag):
					body[field] = v
					mask = append(mask, field)
				case clear:
					mask = append(mask, field)
				}
			}
			set("wallet-secret-version", "walletSecretVersion", f.clearWalletSecret, f.walletSecret)
			set("password-secret-version", "passwordSecretVersion", f.clearPasswordSecret, f.passwordSecret)
			ctx := cmd.Context()
			name, err := r.name(&f.odbRawFlags, args[0])
			if err != nil {
				return err
			}
			if changed("labels") || changed("update-labels") || changed("remove-labels") || f.clearLabels {
				labels, err := s.odbNewLabels(ctx, name, changed, f.labels, f.clearLabels, f.removeLabels, f.updateLabels)
				if err != nil {
					return err
				}
				body["labels"] = labels
				mask = append(mask, "labels")
			}
			if len(mask) == 0 {
				return verbatimErrorf("Must specify at least one valid parameter to update.")
			}
			op, err := s.odbRawOp(ctx, http.MethodPatch, name, f.query("updateMask", strings.Join(slices.Sorted(slices.Values(mask)), ",")), body)
			if err != nil {
				return fmt.Errorf("updating %s: %w", r.kind, err)
			}
			id := cdLastSegment(name)
			return s.odbFinishUpdate(ctx, op, f.async, r.kind, id, name)
		},
	}
	fl := c.Flags()
	f.addLocation(c, r.kind)
	f.addAsync(c)
	f.addRequestID(c)
	fl.StringVar(&f.walletSecret, "wallet-secret-version", "", "The Secret Manager secret version holding the base64-encoded Oracle Wallet ZIP file")
	fl.BoolVar(&f.clearWalletSecret, "clear-wallet-secret-version", false, "Clear the wallet secret version")
	fl.StringVar(&f.passwordSecret, "password-secret-version", "", "The Secret Manager secret version holding the password")
	fl.BoolVar(&f.clearPasswordSecret, "clear-password-secret-version", false, "Clear the password secret version")
	addODBLabelsUpdateFlags(c, &f.labels, &f.updateLabels, &f.removeLabels, &f.clearLabels)
	return c
}

// odbFinishUpdate finishes an update the way gcloud-python's declarative
// update commands do.
func (s *oracleDatabaseCmds) odbFinishUpdate(ctx context.Context, op *oracledatabase.Operation, async bool, kind, id, name string) error {
	if async {
		fmt.Fprintf(s.inv.stderr, "Request issued for: [%s]\n", id)
		fmt.Fprintf(s.inv.stderr, "Check operation [%s] for status.\n", op.Name)
		fmt.Fprintf(s.inv.stderr, "Updated %s [%s].\n", kind, id)
		return emitFormattedTo(s.inv.stdout, op, s.inv.flags.format)
	}
	return s.odbFinishGet(ctx, op, false, "Request issued for: ["+id+"]", name, fmt.Sprintf("Updated %s [%s].", kind, id))
}

func addODBLabelsUpdateFlags(c *cobra.Command, labels, update *map[string]string, remove *[]string, clear *bool) {
	fl := c.Flags()
	fl.StringToStringVar(labels, "labels", nil, "Set the labels to these KEY=VALUE pairs, replacing any existing labels")
	fl.StringToStringVar(update, "update-labels", nil, "List of label KEY=VALUE pairs to update; new keys are added")
	fl.StringSliceVar(remove, "remove-labels", nil, "List of label keys to remove")
	fl.BoolVar(clear, "clear-labels", false, "Remove all labels")
}

// odbLabelsMutex is gcloud-python's labels group: --labels |
// (--update-labels, --clear-labels | --remove-labels).
func odbLabelsMutex(changed func(string) bool) error {
	if changed("labels") && (changed("update-labels") || changed("clear-labels") || changed("remove-labels")) {
		return errors.New("argument --labels: At most one of --labels | --update-labels --clear-labels | --remove-labels can be specified.")
	}
	if changed("clear-labels") && changed("remove-labels") {
		return errors.New("argument --clear-labels: At most one of --clear-labels | --remove-labels can be specified.")
	}
	return nil
}

// odbNewLabels returns the labels an update sets: --labels, or the current
// labels of name with the other label flags applied.
func (s *oracleDatabaseCmds) odbNewLabels(ctx context.Context, name string, changed func(string) bool,
	labels map[string]string, clear bool, remove []string, update map[string]string) (map[string]string, error) {
	if changed("labels") {
		return labels, nil
	}
	got, err := s.odbRawGet(ctx, name)
	if err != nil {
		return nil, err
	}
	current := map[string]string{}
	if m, ok := got["labels"].(map[string]any); ok {
		for k, v := range m {
			current[k] = fmt.Sprint(v)
		}
	}
	out, _ := applyLabelsDiff(current, clear, remove, update)
	if out == nil {
		out = map[string]string{}
	}
	return out, nil
}

func (s *oracleDatabaseCmds) newODBDatabaseConnectionTest() *cobra.Command {
	r := s.odbDatabaseConnectionsResource()
	f := &odbRawFlags{}
	c := &cobra.Command{
		Use: "test DATABASE_CONNECTION", Short: "Test connectivity of a DatabaseConnection",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := r.name(f, args[0])
			if err != nil {
				return err
			}
			var got map[string]any
			if err := s.odbRaw(cmd.Context(), http.MethodPost, name+":test", nil, map[string]any{}, &got); err != nil {
				return fmt.Errorf("testing %s: %w", r.kind, err)
			}
			return emitFormattedTo(s.inv.stdout, got, s.inv.flags.format)
		},
	}
	f.addLocation(c, r.kind)
	return c
}

func (s *oracleDatabaseCmds) newODBDatabaseConnectionExecuteSQL() *cobra.Command {
	r := s.odbDatabaseConnectionsResource()
	f := &odbRawFlags{}
	var sql string
	var params []string
	c := &cobra.Command{
		Use: "execute-sql DATABASE_CONNECTION", Short: "Execute a SQL statement on a DatabaseConnection",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := r.name(f, args[0])
			if err != nil {
				return err
			}
			body := map[string]any{"sqlStatement": sql}
			if len(params) > 0 {
				list := make([]any, 0, len(params))
				for _, p := range params {
					m, err := odbParseSQLParam(p)
					if err != nil {
						return err
					}
					list = append(list, m)
				}
				body["params"] = list
			}
			var got map[string]any
			if err := s.odbRaw(cmd.Context(), http.MethodPost, name+":executeSql", nil, body, &got); err != nil {
				return fmt.Errorf("executing SQL: %w", err)
			}
			return emitFormattedTo(s.inv.stdout, got, s.inv.flags.format)
		},
	}
	f.addLocation(c, r.kind)
	c.Flags().StringVar(&sql, "sql-statement", "", "The SQL statement to execute (required)")
	c.Flags().StringArrayVar(&params, "params", nil,
		"Bind variable: name=NAME,value=JSON_VALUE[,typeName=TYPE]; repeat for each parameter")
	_ = c.MarkFlagRequired("sql-statement")
	return c
}

// odbParseSQLParam parses one --params value, gcloud's ArgObject for
// SqlParameter: name, value (JSON) and typeName.
func odbParseSQLParam(s string) (map[string]any, error) {
	out := map[string]any{}
	for _, kv := range splitArgDictPairs(s) {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return nil, fmt.Errorf("argument --params: Bad syntax for dict arg: [%s].", kv)
		}
		switch k {
		case "name", "typeName":
			out[k] = v
		case "value":
			val, err := parseArgJSON(v)
			if err != nil {
				return nil, fmt.Errorf("argument --params: Invalid JSON value for [value]: %s", v)
			}
			out[k] = val
		default:
			return nil, fmt.Errorf("argument --params: Unknown key [%s]. Valid keys are [name, typeName, value].", k)
		}
	}
	return out, nil
}

// --- odb-networks update and odb-dns-zones ---

func (s *oracleDatabaseCmds) newODBOdbNetworkUpdate() *cobra.Command {
	f := &odbRawFlags{}
	var psc, region string
	var clearSCC, clearPSC, clearLabels bool
	var labels, updateLabels map[string]string
	var removeLabels []string
	c := &cobra.Command{
		Use: "update ODB_NETWORK", Short: "Update an OdbNetwork",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			changed := cmd.Flags().Changed
			if changed("psc-interface-config-network-attachment") && clearPSC {
				return verbatimErrorf("argument --clear-psc-interface-config-network-attachment: At most one of --clear-psc-interface-config-network-attachment | --psc-interface-config-network-attachment can be specified.")
			}
			if (changed("psc-interface-config-network-attachment") || clearPSC) && clearSCC {
				return verbatimErrorf("argument --clear-service-connectivity-config: At most one of --clear-service-connectivity-config | --clear-psc-interface-config-network-attachment --psc-interface-config-network-attachment can be specified.")
			}
			if err := odbLabelsMutex(changed); err != nil {
				return err
			}
			ctx := cmd.Context()
			name, err := s.odbResource(f.location, "odbNetworks", args[0])
			if err != nil {
				return err
			}
			body := map[string]any{}
			var mask []string
			switch {
			case changed("psc-interface-config-network-attachment"):
				attachment, err := s.odbNetworkAttachment(psc, region)
				if err != nil {
					return err
				}
				body["serviceConnectivityConfig"] = map[string]any{"pscInterfaceConfig": map[string]any{"networkAttachment": attachment}}
				mask = append(mask, "serviceConnectivityConfig.pscInterfaceConfig.networkAttachment")
			case clearPSC:
				mask = append(mask, "serviceConnectivityConfig.pscInterfaceConfig.networkAttachment")
			case clearSCC:
				mask = append(mask, "serviceConnectivityConfig")
			}
			if changed("labels") || changed("update-labels") || changed("remove-labels") || clearLabels {
				l, err := s.odbNewLabels(ctx, name, changed, labels, clearLabels, removeLabels, updateLabels)
				if err != nil {
					return err
				}
				body["labels"] = l
				mask = append(mask, "labels")
			}
			if len(mask) == 0 {
				return verbatimErrorf("Must specify at least one valid parameter to update.")
			}
			op, err := s.odbRawOp(ctx, http.MethodPatch, name, f.query("updateMask", strings.Join(slices.Sorted(slices.Values(mask)), ",")), body)
			if err != nil {
				return fmt.Errorf("updating odbNetwork: %w", err)
			}
			return s.odbFinishUpdate(ctx, op, f.async, "odbNetwork", cdLastSegment(name), name)
		},
	}
	f.addLocation(c, "odbNetwork")
	f.addAsync(c)
	f.addRequestID(c)
	c.Flags().StringVar(&psc, "psc-interface-config-network-attachment", "",
		"The Network Attachment used to reach the database over a PSC interface (projects/P/regions/R/networkAttachments/N, or an ID with --region)")
	c.Flags().StringVar(&region, "region", "",
		"The region id of the networkAttachment resource, for a short --psc-interface-config-network-attachment ID")
	c.Flags().BoolVar(&clearPSC, "clear-psc-interface-config-network-attachment", false,
		"Clear the Private Service Connect interface network attachment")
	c.Flags().BoolVar(&clearSCC, "clear-service-connectivity-config", false, "Clear the service connectivity configuration")
	addODBLabelsUpdateFlags(c, &labels, &updateLabels, &removeLabels, &clearLabels)
	return c
}

// odbNetworkAttachment resolves --psc-interface-config-network-attachment,
// a resource argument since gcloud-python 595.0.0: a full
// projects/P/regions/R/networkAttachments/N name, or an ID with --region (and
// the project from --project or core/project).
func (s *oracleDatabaseCmds) odbNetworkAttachment(value, region string) (string, error) {
	if strings.HasPrefix(value, "projects/") {
		return value, nil
	}
	if region == "" {
		return "", verbatimErrorf("Error parsing [psc_interface_config_network_attachment].\n" +
			"The [networkAttachment] resource is not properly specified.\n" +
			"Failed to find attribute [region]. The attribute can be set in the following ways:\n" +
			"- provide the argument `--psc-interface-config-network-attachment` on the command line with a fully specified name\n" +
			"- provide the argument `--region` on the command line")
	}
	project, err := s.inv.project()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("projects/%s/regions/%s/networkAttachments/%s", project, region, value), nil
}

// newODBDNSZoneUpdate is gcloud-python 595.0.0's labels-only
// `odb-networks odb-dns-zones update` (read_modify_update).
func (s *oracleDatabaseCmds) newODBDNSZoneUpdate() *cobra.Command {
	r := s.odbDNSZonesResource()
	f := &odbRawFlags{}
	var clearLabels bool
	var labels, updateLabels map[string]string
	var removeLabels []string
	c := &cobra.Command{
		Use: "update ODB_DNS_ZONE", Short: "Update labels of an OdbDnsZone",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			changed := cmd.Flags().Changed
			if err := odbLabelsMutex(changed); err != nil {
				return err
			}
			if !changed("labels") && !changed("update-labels") && !changed("remove-labels") && !clearLabels {
				return verbatimErrorf("Must specify at least one valid parameter to update.")
			}
			ctx := cmd.Context()
			name, err := r.name(f, args[0])
			if err != nil {
				return err
			}
			l, err := s.odbNewLabels(ctx, name, changed, labels, clearLabels, removeLabels, updateLabels)
			if err != nil {
				return err
			}
			op, err := s.odbRawOp(ctx, http.MethodPatch, name, f.query("updateMask", "labels"), map[string]any{"labels": l})
			if err != nil {
				return fmt.Errorf("updating odbDnsZone: %w", err)
			}
			return s.odbFinishUpdate(ctx, op, f.async, "odbDnsZone", cdLastSegment(name), name)
		},
	}
	odbDNSZoneScope(c, f)
	f.addAsync(c)
	f.addRequestID(c)
	addODBLabelsUpdateFlags(c, &labels, &updateLabels, &removeLabels, &clearLabels)
	return c
}

// odbLocationsResource is gcloud-python 595.0.0's `oracle-database locations`.
func (s *oracleDatabaseCmds) odbLocationsResource() odbRawResource {
	return odbRawResource{
		kind: "location", collection: "locations", listField: "locations",
		parent: func(*odbRawFlags) (string, error) {
			project, err := s.inv.project()
			if err != nil {
				return "", err
			}
			return "projects/" + project, nil
		},
	}
}

func (s *oracleDatabaseCmds) odbDNSZonesResource() odbRawResource {
	return odbRawResource{
		kind: "odbDnsZone", collection: "odbDnsZones", listField: "odbDnsZones",
		parent: func(f *odbRawFlags) (string, error) {
			if f.odbNetwork == "" {
				return "", verbatimErrorf("--odb-network is required")
			}
			return s.odbResource(f.location, "odbNetworks", f.odbNetwork)
		},
	}
}

func odbDNSZoneScope(c *cobra.Command, f *odbRawFlags) {
	f.addLocation(c, "odbDnsZone")
	c.Flags().StringVar(&f.odbNetwork, "odb-network", "", "The odbNetwork id of the odbDnsZone resource")
}

func (s *oracleDatabaseCmds) newODBDNSZoneCreate() *cobra.Command {
	r := s.odbDNSZonesResource()
	f := &odbRawFlags{}
	var domain string
	var labels map[string]string
	c := &cobra.Command{
		Use: "create ODB_DNS_ZONE", Short: "Create a new OdbDnsZone",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			parent, err := r.parent(f)
			if err != nil {
				return err
			}
			body := map[string]any{"domain": domain}
			if len(labels) > 0 {
				body["labels"] = labels
			}
			op, err := s.odbRawOp(ctx, http.MethodPost, parent+"/"+r.collection, f.query("odbDnsZoneId", args[0]), body)
			if err != nil {
				return fmt.Errorf("creating %s: %w", r.kind, err)
			}
			return s.odbFinishGet(ctx, op, f.async, "Create request issued for: ["+args[0]+"]",
				parent+"/"+r.collection+"/"+args[0], fmt.Sprintf("Created %s [%s].", r.kind, args[0]))
		},
	}
	odbDNSZoneScope(c, f)
	f.addAsync(c)
	f.addRequestID(c)
	c.Flags().StringVar(&domain, "domain", "", "The domain name of the OdbDnsZone (required)")
	c.Flags().StringToStringVar(&labels, "labels", nil, "List of label KEY=VALUE pairs to add")
	_ = c.MarkFlagRequired("domain")
	return c
}

// --- create with raw bodies, and raw describe/list, for resources with new fields ---

// odbRawCreateTarget is a resource whose --config-file create sends the
// body unchanged, so fields such as identityConnectorDisabled, odbDnsZone
// and serviceConnectivityConfig get through.
type odbRawCreateTarget struct {
	kind, collection, idParam, listField string
}

func odbRawCreateTargets() map[string]odbRawCreateTarget {
	return map[string]odbRawCreateTarget{
		"cloud-vm-clusters": {kind: "cloudVmCluster", collection: "cloudVmClusters", idParam: "cloudVmClusterId", listField: "cloudVmClusters"},
		"exadb-vm-clusters": {kind: "exadbVmCluster", collection: "exadbVmClusters", idParam: "exadbVmClusterId", listField: "exadbVmClusters"},
		"odb-networks":      {kind: "odbNetwork", collection: "odbNetworks", idParam: "odbNetworkId", listField: "odbNetworks"},
	}
}

// odbRawCreate creates t from configFile, printing what the existing
// create command printed.
func (s *oracleDatabaseCmds) odbRawCreate(cmd *cobra.Command, t odbRawCreateTarget, location, configFile, format, id, label string) error {
	parent, err := s.odbLocationParent(location)
	if err != nil {
		return err
	}
	body, err := configFileBody(configFile)
	if err != nil {
		return err
	}
	op, err := s.odbRawOp(cmd.Context(), http.MethodPost, parent+"/"+t.collection, url.Values{t.idParam: {id}}, body)
	if err != nil {
		return fmt.Errorf("creating %s: %w", label, err)
	}
	fmt.Fprintf(s.inv.stdout, "Create %s [%s] initiated (operation: %s).\n", label, id, op.Name)
	return emitFormattedTo(s.inv.stdout, op, format)
}

// odbRawDescribe describes t, as the existing command did but with every
// field the API returns (e.g. identityConnector).
func (s *oracleDatabaseCmds) odbRawDescribe(ctx context.Context, t odbRawCreateTarget, location, id, format string) error {
	name, err := s.odbResource(location, t.collection, id)
	if err != nil {
		return err
	}
	got, err := s.odbRawGet(ctx, name)
	if err != nil {
		return fmt.Errorf("describing %s: %w", t.kind, err)
	}
	return emitFormattedTo(s.inv.stdout, got, format)
}

func (s *oracleDatabaseCmds) odbRawListTarget(ctx context.Context, t odbRawCreateTarget, location, filter string, pageSize int64, format string) error {
	parent, err := s.odbLocationParent(location)
	if err != nil {
		return err
	}
	q := url.Values{}
	if filter != "" {
		q.Set("filter", filter)
	}
	if pageSize > 0 {
		q.Set("pageSize", strconv.FormatInt(pageSize, 10))
	}
	all, err := s.inv.rawList(ctx, odbEndpoint, "v1/"+parent+"/"+t.collection, q, t.listField)
	if err != nil {
		return fmt.Errorf("listing %s: %w", t.collection, err)
	}
	return emitFormattedTo(s.inv.stdout, all, format)
}

// initOracleDatabaseRaw adds the commands above to the oracle-database groups.
func (s *oracleDatabaseCmds) initOracleDatabaseRaw() {
	for _, p := range []struct {
		group            *cobra.Command
		kind, collection string
	}{
		{s.oracleCloudVmClustersCmd, "cloudVmCluster", "cloudVmClusters"},
		{s.oracleExadbVmClustersCmd, "exadbVmCluster", "exadbVmClusters"},
	} {
		p.group.AddCommand(
			s.newODBIdentityConnectorCmd(p.kind, p.collection, "enable"),
			s.newODBIdentityConnectorCmd(p.kind, p.collection, "disable"),
		)
	}

	conns := s.odbDatabaseConnectionsResource()
	connScope := odbLocationScope(conns.kind)
	dbConns := &cobra.Command{Use: "database-connections", Short: "Manage DatabaseConnection resources"}
	dbConns.AddCommand(
		s.newODBDatabaseConnectionCreate(),
		s.newODBRawDelete(conns, connScope),
		s.newODBRawDescribe(conns, connScope),
		s.newODBDatabaseConnectionExecuteSQL(),
		s.newODBRawList(conns, connScope),
		s.newODBDatabaseConnectionTest(),
		s.newODBDatabaseConnectionUpdate(),
	)

	perf := odbRawResource{kind: "dbSystemComputePerformance", collection: "dbSystemComputePerformances",
		listField: "dbSystemComputePerformances", parent: s.odbLocationParentOf}
	perfs := &cobra.Command{Use: "db-system-compute-performances", Short: "Manage DbSystemComputePerformance resources"}
	perfs.AddCommand(s.newODBRawList(perf, odbLocationScope(perf.kind)))

	flex := odbRawResource{kind: "flexComponent", collection: "flexComponents",
		listField: "flexComponents", parent: s.odbLocationParentOf}
	flexes := &cobra.Command{Use: "flex-components", Short: "Manage FlexComponent resources"}
	flexes.AddCommand(s.newODBRawList(flex, odbLocationScope(flex.kind)))

	s.oracleDatabaseCmd.AddCommand(dbConns, perfs, flexes)

	zones := s.odbDNSZonesResource()
	dnsZones := &cobra.Command{Use: "odb-dns-zones", Short: "Manage OdbDnsZone resources"}
	dnsZones.AddCommand(
		s.newODBDNSZoneCreate(),
		s.newODBRawDelete(zones, odbDNSZoneScope),
		s.newODBRawDescribe(zones, odbDNSZoneScope),
		s.newODBRawList(zones, odbDNSZoneScope),
		s.newODBDNSZoneUpdate(),
	)
	s.oracleOdbNetworksCmd.AddCommand(s.newODBOdbNetworkUpdate(), dnsZones)

	locs := s.odbLocationsResource()
	noScope := func(*cobra.Command, *odbRawFlags) {}
	locations := &cobra.Command{Use: "locations", Short: "Manage Oracle Database locations"}
	locations.AddCommand(s.newODBRawDescribe(locs, noScope), s.newODBRawList(locs, noScope))
	s.oracleDatabaseCmd.AddCommand(locations)
}

// splitArgDictPairs splits an ArgObject/ArgDict value on the commas between
// its key=value pairs, ignoring commas inside quotes, brackets and braces
// (so a JSON value may contain them).
func splitArgDictPairs(s string) []string {
	var out []string
	depth, start := 0, 0
	var quote rune
	for i, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '"' || r == '\'':
			quote = r
		case r == '[' || r == '{':
			depth++
		case r == ']' || r == '}':
			depth--
		case r == ',' && depth == 0:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// parseArgJSON parses a JSON (or YAML scalar) value, as gcloud's arg_json
// type does: 10 is a number, "ACTIVE" and ACTIVE are strings.
func parseArgJSON(s string) (any, error) {
	var v any
	if err := yaml.Unmarshal([]byte(s), &v); err != nil {
		return nil, err
	}
	return convertYAMLKeys(v), nil
}
