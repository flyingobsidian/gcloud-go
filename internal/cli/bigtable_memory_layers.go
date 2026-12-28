package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	bigtableadmin "google.golang.org/api/bigtableadmin/v2"
)

// --- gcloud bigtable memory-layers (#2332) ---
//
// gcloud-python 595.0.0 promotes `bigtable memory-layers describe|list|update`
// to GA. A cluster's memory layer is the singleton
// projects/P/instances/I/clusters/C/memoryLayer.

// btMemoryLayerPollInterval is how often update polls its operation.
const btMemoryLayerPollInterval = 2 * time.Second

func (s *bigtableCmds) initBigtableMemoryLayers() {
	g := &cobra.Command{Use: "memory-layers", Short: "Manage Cloud Bigtable memory layers"}
	describe := &cobra.Command{
		Use: "describe CLUSTER", Short: "Describe a Bigtable memory layer",
		Args: cobra.ExactArgs(1), RunE: s.runBtMLDescribe,
	}
	list := &cobra.Command{
		Use: "list", Short: "List Bigtable memory layers",
		Args: cobra.NoArgs, RunE: s.runBtMLList,
	}
	update := &cobra.Command{
		Use: "update CLUSTER", Short: "Update a Bigtable memory layer",
		Args: cobra.ExactArgs(1), RunE: s.runBtMLUpdate,
	}
	for _, c := range []*cobra.Command{describe, update} {
		c.Flags().StringVar(&s.flagBtMLInstance, "instance", "", "Cloud Bigtable instance for the cluster")
	}
	list.Flags().StringVar(&s.flagBtMLInstance, "instance", "", "The instance to list memory layers for")
	list.Flags().StringVar(&s.flagBtMLCluster, "cluster", "", "The cluster to list memory layers for")
	update.Flags().BoolVar(&s.flagBtMLEnable, "enable", false, "Enable the memory layer for the cluster.")
	update.Flags().BoolVar(&s.flagBtMLDisable, "disable", false, "Disable the memory layer for the cluster.")
	update.MarkFlagsMutuallyExclusive("enable", "disable")
	update.MarkFlagsOneRequired("enable", "disable")
	update.Flags().BoolVar(&s.flagBtMLAsync, "async", false,
		"Return immediately, without waiting for the operation in progress to complete.")
	g.AddCommand(describe, list, update)
	s.bigtableCmd.AddCommand(g)
}

// btMemoryLayerName returns CLUSTER's memory layer name.
func (s *bigtableCmds) btMemoryLayerName(cluster string) (string, error) {
	if !strings.HasPrefix(cluster, "projects/") && s.flagBtMLInstance == "" {
		return "", fmt.Errorf("Error parsing [cluster]. The [cluster] resource is not properly specified. Failed to find attribute [instance].")
	}
	name, err := s.btClusterName(s.flagBtMLInstance, cluster)
	if err != nil {
		return "", err
	}
	return name + "/memoryLayer", nil
}

func (s *bigtableCmds) runBtMLDescribe(cmd *cobra.Command, args []string) error {
	name, err := s.btMemoryLayerName(args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().BigtableAdmin(ctx)
	if err != nil {
		return err
	}
	got, err := svc.Projects.Instances.Clusters.GetMemoryLayer(name).Context(ctx).Do()
	if err != nil {
		return err
	}
	return s.inv.emit(got)
}

// btMemoryLayerListParent is memory_layers.List's parent: the cluster when
// --cluster is given, otherwise every cluster of --instance.
func (s *bigtableCmds) btMemoryLayerListParent() (string, error) {
	if strings.HasPrefix(s.flagBtMLCluster, "projects/") {
		return s.flagBtMLCluster, nil
	}
	if s.flagBtMLInstance == "" {
		return "", fmt.Errorf("Invalid value for [--instance]: --instance must be specified")
	}
	inst, err := s.btInstanceName(s.flagBtMLInstance)
	if err != nil {
		return "", err
	}
	cluster := s.flagBtMLCluster
	if cluster == "" {
		cluster = "-"
	}
	return inst + "/clusters/" + cluster, nil
}

func (s *bigtableCmds) runBtMLList(cmd *cobra.Command, args []string) error {
	parent, err := s.btMemoryLayerListParent()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().BigtableAdmin(ctx)
	if err != nil {
		return err
	}
	var all []*bigtableadmin.MemoryLayer
	err = svc.Projects.Instances.Clusters.MemoryLayers.List(parent).Pages(ctx, func(r *bigtableadmin.ListMemoryLayersResponse) error {
		all = append(all, r.MemoryLayers...)
		return nil
	})
	if err != nil {
		return err
	}
	return emitBtMemoryLayers(s, all)
}

// emitBtMemoryLayers prints the layers with gcloud-python's list format,
// table(cluster():sort=1:label=CLUSTER, state:label=STATE), unless a
// --format is given.
func emitBtMemoryLayers(s *bigtableCmds, all []*bigtableadmin.MemoryLayer) error {
	if s.inv.flags.format != "" {
		return s.inv.emit(all)
	}
	if len(all) == 0 {
		fmt.Fprintln(s.inv.stderr, "Listed 0 items.")
		return nil
	}
	rows := make([][]string, 0, len(all))
	for _, ml := range all {
		cluster := ""
		if parts := strings.Split(ml.Name, "/"); len(parts) >= 2 {
			cluster = parts[len(parts)-2]
		}
		rows = append(rows, []string{cluster, ml.State})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })
	header := []string{"CLUSTER", "STATE"}
	widths := make([]int, len(header))
	for _, row := range append([][]string{header}, rows...) {
		for i, c := range row {
			widths[i] = max(widths[i], len(c))
		}
	}
	for _, row := range append([][]string{header}, rows...) {
		if err := writePadded(s.inv.stdout, row, widths); err != nil {
			return err
		}
	}
	return nil
}

func (s *bigtableCmds) runBtMLUpdate(cmd *cobra.Command, args []string) error {
	name, err := s.btMemoryLayerName(args[0])
	if err != nil {
		return err
	}
	ml := &bigtableadmin.MemoryLayer{}
	if s.flagBtMLEnable {
		ml.MemoryConfig = &bigtableadmin.GoogleBigtableAdminV2MemoryLayerMemoryConfig{}
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().BigtableAdmin(ctx)
	if err != nil {
		return err
	}
	op, err := svc.Projects.Instances.Clusters.UpdateMemoryLayer(name, ml).UpdateMask("memory_config").Context(ctx).Do()
	if err != nil {
		return err
	}
	if s.flagBtMLAsync {
		fmt.Fprintf(s.inv.stderr, "Update in progress for memory layer [%s].\n", name)
		return nil
	}
	cluster := strings.TrimSuffix(name, "/memoryLayer")
	cluster = cluster[strings.LastIndex(cluster, "/")+1:]
	fmt.Fprintf(s.inv.stderr, "Updating memory layer for cluster [%s]...", cluster)
	done, err := btWaitOp(ctx, svc, op, btMemoryLayerPollInterval)
	if err != nil {
		fmt.Fprintln(s.inv.stderr, "failed.")
		return err
	}
	fmt.Fprintln(s.inv.stderr, "done.")
	var got bigtableadmin.MemoryLayer
	if len(done.Response) > 0 {
		if err := json.Unmarshal(done.Response, &got); err != nil {
			return err
		}
	}
	return s.inv.emit(&got)
}

// btWaitOp polls a Bigtable admin operation until it is done and returns
// its error, if any, as the error.
func btWaitOp(ctx context.Context, svc *bigtableadmin.Service, op *bigtableadmin.Operation, interval time.Duration) (*bigtableadmin.Operation, error) {
	for !op.Done {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(interval):
		}
		got, err := svc.Operations.Get(op.Name).Context(ctx).Do()
		if err != nil {
			return nil, err
		}
		op = got
	}
	if op.Error != nil {
		return nil, fmt.Errorf("%s", op.Error.Message)
	}
	return op, nil
}
