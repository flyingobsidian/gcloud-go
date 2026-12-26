package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	hypercomputecluster "google.golang.org/api/hypercomputecluster/v1"
	"gopkg.in/yaml.v3"
)

// --- gcloud cluster-director (#1946) ---
//
// gcloud-python promoted cluster-director to GA in 583.0.0. The commands use
// hypercomputecluster v1. clusters create and update take the cluster body
// from --config (a JSON object or a file); Python's granular flags
// (--create-network, --slurm-node-sets, ...) are not ported. Python dropped
// --config in 593.0.0, but gcloud-go keeps it because it has no other way to
// describe a cluster. clusters export and import (593.0.0) are Python's
// generated declarative commands; see export_schema.go.
//
// Clusters are sent and read as raw JSON (cdCall, #2355): the vendored
// hypercomputecluster v1 client lacks serviceAccount on Slurm login nodes and
// node sets (GA in gcloud-python 595.0.0), so its typed Cluster would drop it.

func (s *clusterDirectorCmds) initClusterDirector() {
	clusters := []*cobra.Command{s.cdClCreateCmd, s.cdClDeleteCmd, s.cdClDescribeCmd, s.cdClExportCmd, s.cdClImportCmd, s.cdClListCmd, s.cdClUpdateCmd}
	for _, c := range clusters {
		c.Flags().StringVar(&s.flagCDLocation, "location", "", "Location ID of the cluster resource")
		if c != s.cdClExportCmd {
			c.Flags().StringVar(&s.flagCDFormat, "format", "", "Output format")
		}
	}
	s.cdClExportCmd.Flags().StringVar(&s.flagCDDestination, "destination", "",
		"Path to a YAML file where the configuration will be exported (defaults to standard output)")
	s.cdClImportCmd.Flags().StringVar(&s.flagCDSource, "source", "",
		"Path to a YAML file containing the configuration export data (defaults to standard input)")
	for _, c := range []*cobra.Command{s.cdClCreateCmd, s.cdClDeleteCmd, s.cdClImportCmd, s.cdClUpdateCmd} {
		c.Flags().BoolVar(&s.flagCDAsync, "async", false,
			"Return immediately, without waiting for the operation in progress to complete")
	}
	for _, c := range []*cobra.Command{s.cdClCreateCmd, s.cdClUpdateCmd} {
		c.Flags().StringVar(&s.flagCDConfig, "config", "",
			"Configuration of the cluster specs in the form of a JSON object (or a file containing one) (required)")
		_ = c.MarkFlagRequired("config")
	}
	s.cdClUpdateCmd.Flags().StringVar(&s.flagCDUpdateMask, "update-mask", "",
		`Update mask to specify the fields to update, for example "description,labels" (required)`)
	_ = s.cdClUpdateCmd.MarkFlagRequired("update-mask")
	for _, c := range []*cobra.Command{s.cdClListCmd, s.cdLocListCmd} {
		c.Flags().Int64Var(&s.flagCDPageSize, "page-size", 0, "Maximum results per page")
		c.Flags().IntVar(&s.flagCDLimit, "limit", 0, "Maximum number of resources to list")
	}
	s.cdOpDescribeCmd.Flags().StringVar(&s.flagCDLocation, "location", "", "The location id of the operation resource")
	for _, c := range []*cobra.Command{s.cdOpDescribeCmd, s.cdLocDescribeCmd, s.cdLocListCmd} {
		c.Flags().StringVar(&s.flagCDFormat, "format", "", "Output format")
	}

	s.cdClustersCmd.AddCommand(clusters...)
	s.cdOperationsCmd.AddCommand(s.cdOpDescribeCmd)
	s.cdLocationsCmd.AddCommand(s.cdLocDescribeCmd, s.cdLocListCmd)
	s.clusterDirectorCmd.AddCommand(s.cdClustersCmd, s.cdOperationsCmd, s.cdLocationsCmd)
}

// cdName resolves a positional (an ID with --location, or a full name) to
// projects/P/locations/L/COLLECTION/ID.
func (s *clusterDirectorCmds) cdName(collection, arg string) (string, error) {
	if strings.HasPrefix(arg, "projects/") {
		return arg, nil
	}
	parent, err := s.cdParent()
	if err != nil {
		return "", err
	}
	return parent + "/" + collection + "/" + arg, nil
}

// cdParent returns projects/P/locations/L from --location.
func (s *clusterDirectorCmds) cdParent() (string, error) {
	if s.flagCDLocation == "" {
		return "", fmt.Errorf("--location is required")
	}
	project, err := s.inv.project()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("projects/%s/locations/%s", project, s.flagCDLocation), nil
}

// cdLastSegment returns the ID at the end of a resource name.
func cdLastSegment(name string) string {
	return name[strings.LastIndex(name, "/")+1:]
}

// cdConfig decodes --config, a JSON (or YAML) object or the path of a file
// holding one, into a cluster body, rejecting unknown fields as Python's
// DictToMessageWithErrorCheck does. A serviceAccount on the Slurm login nodes
// or a node set must have only email and scopes; scopes default to
// cloud-platform, as in Python's _MakeSlurmServiceAccount.
func (s *clusterDirectorCmds) cdConfig() (map[string]any, error) {
	data := []byte(s.flagCDConfig)
	if info, err := os.Stat(s.flagCDConfig); err == nil && info.Mode().IsRegular() {
		if data, err = os.ReadFile(s.flagCDConfig); err != nil {
			return nil, fmt.Errorf("reading --config: %w", err)
		}
	}
	var generic any
	if err := yaml.Unmarshal(data, &generic); err != nil {
		return nil, fmt.Errorf("invalid --config: %w", err)
	}
	body, ok := convertYAMLKeys(generic).(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid --config: expected a JSON object")
	}
	// Check the service accounts, then validate the rest against the typed
	// Cluster (which has no serviceAccount) on a copy without them.
	for _, h := range cdServiceAccountHolders(body) {
		raw, ok := h.holder["serviceAccount"]
		if !ok {
			continue
		}
		sa, err := cdDecodeServiceAccount(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid --config: %w", err)
		}
		if len(sa.Scopes) == 0 {
			sa.Scopes = []string{cdCloudPlatformScope}
		}
		h.holder["serviceAccount"] = sa
	}
	jsonBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("invalid --config: %w", err)
	}
	var stripped map[string]any
	if err := json.Unmarshal(jsonBytes, &stripped); err != nil {
		return nil, fmt.Errorf("invalid --config: %w", err)
	}
	for _, h := range cdServiceAccountHolders(stripped) {
		delete(h.holder, "serviceAccount")
	}
	if jsonBytes, err = json.Marshal(stripped); err != nil {
		return nil, fmt.Errorf("invalid --config: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(jsonBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&hypercomputecluster.Cluster{}); err != nil {
		return nil, fmt.Errorf("invalid --config: %w", err)
	}
	return body, nil
}

// cdCloudPlatformScope is the default scope of a Slurm service account.
const cdCloudPlatformScope = "https://www.googleapis.com/auth/cloud-platform"

// cdServiceAccount is hypercomputecluster v1's ServiceAccount message.
type cdServiceAccount struct {
	Email  string   `json:"email,omitempty"`
	Scopes []string `json:"scopes,omitempty"`
}

func cdDecodeServiceAccount(raw any) (*cdServiceAccount, error) {
	data, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	sa := &cdServiceAccount{}
	if err := dec.Decode(sa); err != nil {
		return nil, err
	}
	return sa, nil
}

// cdSAHolder is a cluster component that may set serviceAccount, with the
// label gcloud-python's _service_account_check uses for it.
type cdSAHolder struct {
	label  string
	holder map[string]any
}

// cdServiceAccountHolders returns the Slurm login nodes and node sets of a
// cluster body, as CollectServiceAccountUsages walks them.
func cdServiceAccountHolders(cluster map[string]any) []cdSAHolder {
	orchestrator, _ := cluster["orchestrator"].(map[string]any)
	slurm, _ := orchestrator["slurm"].(map[string]any)
	if slurm == nil {
		return nil
	}
	var holders []cdSAHolder
	if login, ok := slurm["loginNodes"].(map[string]any); ok {
		holders = append(holders, cdSAHolder{"login nodes", login})
	}
	nodeSets, _ := slurm["nodeSets"].([]any)
	for _, ns := range nodeSets {
		if m, ok := ns.(map[string]any); ok {
			id, _ := m["id"].(string)
			holders = append(holders, cdSAHolder{fmt.Sprintf("node set %q", id), m})
		}
	}
	return holders
}

// cdServiceAccountUsages maps each component of cluster to its lowercased
// service account email, or "" when it has none.
func cdServiceAccountUsages(cluster map[string]any) map[string]string {
	usages := map[string]string{}
	for _, h := range cdServiceAccountHolders(cluster) {
		email := ""
		switch sa := h.holder["serviceAccount"].(type) {
		case *cdServiceAccount:
			email = sa.Email
		case map[string]any:
			email, _ = sa["email"].(string)
		}
		usages[h.label] = strings.ToLower(email)
	}
	return usages
}

// cdCall sends a hypercomputecluster v1 request as raw JSON, with the query
// parameters the generated client adds.
func (s *clusterDirectorCmds) cdCall(ctx context.Context, method, path string, query url.Values, body, out any) error {
	if query == nil {
		query = url.Values{}
	}
	query.Set("alt", "json")
	query.Set("prettyPrint", "false")
	return s.inv.rawConfigCall(ctx, "https://hypercomputecluster.googleapis.com/", method, "v1/"+path, query, body, out)
}

// cdGetCluster returns the cluster called name as a JSON object.
func (s *clusterDirectorCmds) cdGetCluster(ctx context.Context, name string) (map[string]any, error) {
	got := map[string]any{}
	if err := s.cdCall(ctx, "GET", name, nil, nil, &got); err != nil {
		return nil, err
	}
	return got, nil
}

// cdWait prints issued (gcloud's "request issued" line) and, unless --async,
// waits for op. It returns the finished operation, or nil with --async.
func (s *clusterDirectorCmds) cdWait(ctx context.Context, svc *hypercomputecluster.Service, op *hypercomputecluster.Operation, issued string) (*hypercomputecluster.Operation, error) {
	fmt.Fprintln(s.inv.stderr, issued)
	if s.flagCDAsync {
		return nil, nil
	}
	fmt.Fprintf(s.inv.stderr, "Waiting for operation [%s] to complete...", op.Name)
	interval := time.Second
	for !op.Done {
		time.Sleep(interval)
		if interval *= 2; interval > 10*time.Second {
			interval = 10 * time.Second
		}
		got, err := svc.Projects.Locations.Operations.Get(op.Name).Context(ctx).Do()
		if err != nil {
			fmt.Fprintln(s.inv.stderr, "failed.")
			return nil, fmt.Errorf("polling operation %s: %w", op.Name, err)
		}
		op = got
	}
	if op.Error != nil {
		fmt.Fprintln(s.inv.stderr, "failed.")
		return nil, newOperationError(op.Error)
	}
	fmt.Fprintln(s.inv.stderr, "done.")
	return op, nil
}

// cdCreateOrUpdate finishes a create or update: with --async it prints the
// operation, otherwise it waits and prints the resulting cluster.
func (s *clusterDirectorCmds) cdCreateOrUpdate(ctx context.Context, svc *hypercomputecluster.Service, op *hypercomputecluster.Operation, verb, name string) error {
	id := cdLastSegment(name)
	done, err := s.cdWait(ctx, svc, op, fmt.Sprintf("%s request issued for: [%s]", verb, id))
	if err != nil {
		return err
	}
	if done == nil {
		return emitFormattedTo(s.inv.stdout, op, s.flagCDFormat)
	}
	got := map[string]any{}
	if err := json.Unmarshal(done.Response, &got); err != nil {
		return fmt.Errorf("decoding operation response: %w", err)
	}
	past := map[string]string{"Create": "Created", "Update": "Updated"}[verb]
	fmt.Fprintf(s.inv.stderr, "%s cluster [%s].\n", past, id)
	return emitFormattedTo(s.inv.stdout, got, s.flagCDFormat)
}

func (s *clusterDirectorCmds) runCDClCreate(cmd *cobra.Command, args []string) error {
	name, err := s.cdName("clusters", args[0])
	if err != nil {
		return err
	}
	cluster, err := s.cdConfig()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().HypercomputeCluster(ctx)
	if err != nil {
		return err
	}
	s.cdWarnServiceAccounts(ctx, cdProject(name), cdServiceAccountUsages(cluster))
	parent := name[:strings.LastIndex(name, "/clusters/")]
	op := &hypercomputecluster.Operation{}
	if err := s.cdCall(ctx, "POST", parent+"/clusters", url.Values{"clusterId": {cdLastSegment(name)}}, cluster, op); err != nil {
		return fmt.Errorf("creating cluster: %w", err)
	}
	return s.cdCreateOrUpdate(ctx, svc, op, "Create", name)
}

func (s *clusterDirectorCmds) runCDClUpdate(cmd *cobra.Command, args []string) error {
	name, err := s.cdName("clusters", args[0])
	if err != nil {
		return err
	}
	cluster, err := s.cdConfig()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().HypercomputeCluster(ctx)
	if err != nil {
		return err
	}
	// Like Python, only warn about service accounts the update changes.
	if usages := cdServiceAccountUsages(cluster); len(usages) > 0 {
		if existing, err := s.cdGetCluster(ctx, name); err == nil {
			old := cdServiceAccountUsages(existing)
			for component, email := range usages {
				if prev, ok := old[component]; ok && prev == email {
					delete(usages, component)
				}
			}
			s.cdWarnServiceAccounts(ctx, cdProject(name), usages)
		}
	}
	op := &hypercomputecluster.Operation{}
	if err := s.cdCall(ctx, "PATCH", name, url.Values{"updateMask": {s.flagCDUpdateMask}}, cluster, op); err != nil {
		return fmt.Errorf("updating cluster: %w", err)
	}
	return s.cdCreateOrUpdate(ctx, svc, op, "Update", name)
}

func (s *clusterDirectorCmds) runCDClDelete(cmd *cobra.Command, args []string) error {
	name, err := s.cdName("clusters", args[0])
	if err != nil {
		return err
	}
	id := cdLastSegment(name)
	if err := s.inv.promptContinue(fmt.Sprintf("You are about to delete cluster [%s]", id), ""); err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().HypercomputeCluster(ctx)
	if err != nil {
		return err
	}
	op, err := svc.Projects.Locations.Clusters.Delete(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("deleting cluster: %w", err)
	}
	done, err := s.cdWait(ctx, svc, op, fmt.Sprintf("Delete request issued for: [%s]", id))
	if err != nil {
		return err
	}
	if done == nil {
		fmt.Fprintf(s.inv.stderr, "Check operation [%s] for status.\n", op.Name)
		return emitFormattedTo(s.inv.stdout, op, s.flagCDFormat)
	}
	fmt.Fprintf(s.inv.stderr, "Deleted cluster [%s].\n", id)
	return nil
}

func (s *clusterDirectorCmds) runCDClDescribe(cmd *cobra.Command, args []string) error {
	name, err := s.cdName("clusters", args[0])
	if err != nil {
		return err
	}
	got, err := s.cdGetCluster(cmd.Context(), name)
	if err != nil {
		return fmt.Errorf("describing cluster: %w", err)
	}
	return emitFormattedTo(s.inv.stdout, got, s.flagCDFormat)
}

// runCDClExport writes the cluster as YAML without the fields its export
// schema disallows (output-only fields), like gcloud-python's generated
// export command.
func (s *clusterDirectorCmds) runCDClExport(cmd *cobra.Command, args []string) error {
	name, err := s.cdName("clusters", args[0])
	if err != nil {
		return err
	}
	got, err := s.cdGetCluster(cmd.Context(), name)
	if err != nil {
		return fmt.Errorf("exporting cluster: %w", err)
	}
	exported, warnings, err := exportResource(got, "hypercomputecluster", "v1", "Cluster")
	if err != nil {
		return err
	}
	for _, w := range warnings {
		fmt.Fprintf(s.inv.stderr, "WARNING: %s\n", w)
	}
	if !cmd.Flags().Changed("destination") {
		return emitPyYAML(s.inv.stdout, exported)
	}
	f, err := os.Create(s.flagCDDestination)
	if err != nil {
		return fmt.Errorf("creating destination: %w", err)
	}
	if err := emitPyYAML(f, exported); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	exportedName, _ := got["name"].(string)
	fmt.Fprintf(s.inv.stderr, "Exported [%s] to '%s'.\n", exportedName, s.flagCDDestination)
	return nil
}

// runCDClImport validates the YAML from --source (or stdin) against the
// export schema, then patches the cluster with update mask "*", or creates
// it when it does not exist. Like gcloud-python it sends nothing when the
// imported cluster equals the existing one.
func (s *clusterDirectorCmds) runCDClImport(cmd *cobra.Command, args []string) error {
	name, err := s.cdName("clusters", args[0])
	if err != nil {
		return err
	}
	var data []byte
	if s.flagCDSource == "" || s.flagCDSource == "-" {
		data, err = io.ReadAll(s.inv.stdin)
	} else {
		data, err = os.ReadFile(s.flagCDSource)
	}
	if err != nil {
		return fmt.Errorf("reading --source: %w", err)
	}
	imported := map[string]any{}
	if err := importResource(data, &imported, "hypercomputecluster", "v1", "Cluster"); err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().HypercomputeCluster(ctx)
	if err != nil {
		return err
	}
	existing, err := s.cdGetCluster(ctx, name)
	op := &hypercomputecluster.Operation{}
	switch {
	case err == nil:
		if cdSameCluster(imported, existing) {
			importedName, _ := imported["name"].(string)
			if importedName == "" {
				importedName = "None"
			}
			fmt.Fprintf(s.inv.stderr, "Request not sent for [%s]: No changes detected.\n", importedName)
			return nil
		}
		err = s.cdCall(ctx, "PATCH", name, url.Values{"updateMask": {"*"}}, imported, op)
	case isNotFound(err):
		parent := name[:strings.LastIndex(name, "/clusters/")]
		err = s.cdCall(ctx, "POST", parent+"/clusters", url.Values{"clusterId": {cdLastSegment(name)}}, imported, op)
	default:
		return fmt.Errorf("importing cluster: %w", err)
	}
	if err != nil {
		return fmt.Errorf("importing cluster: %w", err)
	}
	done, err := s.cdWait(ctx, svc, op, fmt.Sprintf("Request issued for: [%s]", cdLastSegment(name)))
	if err != nil {
		return err
	}
	if done == nil {
		fmt.Fprintf(s.inv.stderr, "Check operation [%s] for status.\n", op.Name)
		return emitFormattedTo(s.inv.stdout, op, s.flagCDFormat)
	}
	got, err := s.cdGetCluster(ctx, name)
	if err != nil {
		return fmt.Errorf("importing cluster: %w", err)
	}
	return emitFormattedTo(s.inv.stdout, got, s.flagCDFormat)
}

// cdSameCluster reports whether two clusters encode to the same JSON, as
// apitools message equality does for the import's abort_if_equivalent.
func cdSameCluster(a, b map[string]any) bool {
	ja, errA := json.Marshal(a)
	jb, errB := json.Marshal(b)
	return errA == nil && errB == nil && bytes.Equal(ja, jb)
}

func (s *clusterDirectorCmds) runCDClList(cmd *cobra.Command, args []string) error {
	parent, err := s.cdParent()
	if err != nil {
		return err
	}
	var all []map[string]any
	pageToken := ""
	for {
		q := url.Values{}
		if s.flagCDPageSize > 0 {
			q.Set("pageSize", fmt.Sprint(s.flagCDPageSize))
		}
		if pageToken != "" {
			q.Set("pageToken", pageToken)
		}
		var resp struct {
			Clusters      []map[string]any `json:"clusters"`
			NextPageToken string           `json:"nextPageToken"`
		}
		if err := s.cdCall(cmd.Context(), "GET", parent+"/clusters", q, nil, &resp); err != nil {
			return fmt.Errorf("listing clusters: %w", err)
		}
		all = append(all, resp.Clusters...)
		if s.flagCDLimit > 0 && len(all) >= s.flagCDLimit {
			all = all[:s.flagCDLimit]
			break
		}
		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}
	return emitFormattedTo(s.inv.stdout, all, s.flagCDFormat)
}

func (s *clusterDirectorCmds) runCDOpDescribe(cmd *cobra.Command, args []string) error {
	name, err := s.cdName("operations", args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().HypercomputeCluster(ctx)
	if err != nil {
		return err
	}
	got, err := svc.Projects.Locations.Operations.Get(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("describing operation: %w", err)
	}
	return emitFormattedTo(s.inv.stdout, got, s.flagCDFormat)
}

func (s *clusterDirectorCmds) runCDLocDescribe(cmd *cobra.Command, args []string) error {
	name := args[0]
	if !strings.HasPrefix(name, "projects/") {
		project, err := s.inv.project()
		if err != nil {
			return err
		}
		name = fmt.Sprintf("projects/%s/locations/%s", project, name)
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().HypercomputeCluster(ctx)
	if err != nil {
		return err
	}
	got, err := svc.Projects.Locations.Get(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("describing location: %w", err)
	}
	return emitFormattedTo(s.inv.stdout, got, s.flagCDFormat)
}

func (s *clusterDirectorCmds) runCDLocList(cmd *cobra.Command, args []string) error {
	project, err := s.inv.project()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().HypercomputeCluster(ctx)
	if err != nil {
		return err
	}
	var all []*hypercomputecluster.Location
	pageToken := ""
	for {
		call := svc.Projects.Locations.List("projects/" + project).Context(ctx)
		if s.flagCDPageSize > 0 {
			call = call.PageSize(s.flagCDPageSize)
		}
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}
		resp, err := call.Do()
		if err != nil {
			return fmt.Errorf("listing locations: %w", err)
		}
		all = append(all, resp.Locations...)
		if s.flagCDLimit > 0 && len(all) >= s.flagCDLimit {
			all = all[:s.flagCDLimit]
			break
		}
		if resp.NextPageToken == "" {
			break
		}
		pageToken = resp.NextPageToken
	}
	return emitFormattedTo(s.inv.stdout, all, s.flagCDFormat)
}

// clusterDirectorCmds holds the commands and flag values of one invocation's
// "cluster-director" command group, so invocations don't share state (#2070).
type clusterDirectorCmds struct {
	inv *invocation

	clusterDirectorCmd *cobra.Command
	cdClustersCmd      *cobra.Command
	cdClCreateCmd      *cobra.Command
	cdClDeleteCmd      *cobra.Command
	cdClDescribeCmd    *cobra.Command
	cdClExportCmd      *cobra.Command
	cdClImportCmd      *cobra.Command
	cdClListCmd        *cobra.Command
	cdClUpdateCmd      *cobra.Command
	cdOperationsCmd    *cobra.Command
	cdOpDescribeCmd    *cobra.Command
	cdLocationsCmd     *cobra.Command
	cdLocDescribeCmd   *cobra.Command
	cdLocListCmd       *cobra.Command

	flagCDLocation    string
	flagCDFormat      string
	flagCDAsync       bool
	flagCDConfig      string
	flagCDUpdateMask  string
	flagCDDestination string
	flagCDSource      string
	flagCDPageSize    int64
	flagCDLimit       int
}

// newClusterDirectorCmd returns the "cluster-director" command group for inv.
func newClusterDirectorCmd(inv *invocation) *cobra.Command {
	return newClusterDirectorCmds(inv).clusterDirectorCmd
}

// newClusterDirectorCmds builds the "cluster-director" command group for inv
// and returns its state.
func newClusterDirectorCmds(inv *invocation) *clusterDirectorCmds {
	s := &clusterDirectorCmds{inv: inv}
	s.clusterDirectorCmd = &cobra.Command{Use: "cluster-director", Short: "Manage Cluster Director resources"}
	s.cdClustersCmd = &cobra.Command{Use: "clusters", Short: "Manage Cluster Director clusters"}
	s.cdClCreateCmd = &cobra.Command{
		Use: "create CLUSTER", Short: "Creates a Cluster Director resource (cluster spec from --config)",
		Args: cobra.ExactArgs(1), RunE: s.runCDClCreate,
	}
	s.cdClDeleteCmd = &cobra.Command{
		Use: "delete CLUSTER", Short: "Deletes a Cluster Director resource",
		Args: cobra.ExactArgs(1), RunE: s.runCDClDelete,
	}
	s.cdClDescribeCmd = &cobra.Command{
		Use: "describe CLUSTER", Short: "Gets details of a Cluster Director resource",
		Args: cobra.ExactArgs(1), RunE: s.runCDClDescribe,
	}
	s.cdClExportCmd = &cobra.Command{
		Use: "export CLUSTER", Short: "Exports a Cluster Director resource",
		Long: "Exports a Cluster Director resource configuration to a YAML file.",
		Args: cobra.ExactArgs(1), RunE: s.runCDClExport,
	}
	s.cdClImportCmd = &cobra.Command{
		Use: "import CLUSTER", Short: "Imports a Cluster Director resource",
		Long: "Imports a Cluster Director resource configuration from a YAML file.",
		Args: cobra.ExactArgs(1), RunE: s.runCDClImport,
	}
	s.cdClListCmd = &cobra.Command{
		Use: "list", Short: "List Cluster Director resources",
		Args: cobra.NoArgs, RunE: s.runCDClList,
	}
	s.cdClUpdateCmd = &cobra.Command{
		Use: "update CLUSTER", Short: "Updates a Cluster Director resource (fields from --config and --update-mask)",
		Args: cobra.ExactArgs(1), RunE: s.runCDClUpdate,
	}
	s.cdOperationsCmd = &cobra.Command{Use: "operations", Short: "Manage Cluster Director operations"}
	s.cdOpDescribeCmd = &cobra.Command{
		Use: "describe OPERATION", Short: "Describe an operation",
		Args: cobra.ExactArgs(1), RunE: s.runCDOpDescribe,
	}
	s.cdLocationsCmd = &cobra.Command{Use: "locations", Short: "Manage Cluster Director locations"}
	s.cdLocDescribeCmd = &cobra.Command{
		Use: "describe LOCATION", Short: "Describe a location",
		Args: cobra.ExactArgs(1), RunE: s.runCDLocDescribe,
	}
	s.cdLocListCmd = &cobra.Command{
		Use: "list", Short: "List locations",
		Args: cobra.NoArgs, RunE: s.runCDLocList,
	}
	s.initClusterDirector()
	return s
}
