package cli

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"

	"github.com/spf13/cobra"
	networkservices "google.golang.org/api/networkservices/v1"
)

// --- gcloud service-extensions wasm-plugins (#1047) ---
//
// describe, export, import and list use raw JSON (#2379): the vendored
// networkservices/v1 WasmPlugin lacks kmsKeyName (GA in gcloud-python
// 595.0.0, --kms-key-name), so its typed struct dropped it from imports and
// output.

func (s *serviceExtensionsCmds) initServiceExtensionsWasmPlugins() {
	all := []*cobra.Command{
		s.seWasmDeleteCmd, s.seWasmDescribeCmd,
		s.seWasmExportCmd, s.seWasmImportCmd,
		s.seWasmListCmd,
	}
	for _, c := range all {
		c.Flags().StringVar(&s.flagSeWasmLocation, "location", "", "Location (required)")
		_ = c.MarkFlagRequired("location")
		c.Flags().StringVar(&s.flagSeWasmFormat, "format", "", "Output format")
	}
	nsBindExportFlags(s.seWasmExportCmd, &s.flagSeWasmDestination)
	nsBindImportFlags(s.seWasmImportCmd, &s.flagSeWasmSource)
	s.seWasmListCmd.Flags().Int64Var(&s.flagSeWasmPageSize, "page-size", 0, "Maximum results per page")

	s.seWasmPluginsCmd.AddCommand(all...)
	s.serviceExtensionsCmd.AddCommand(s.seWasmPluginsCmd)
}

func (s *serviceExtensionsCmds) seWasmName(id string) (string, error) {
	return s.seResource(s.flagSeWasmLocation, "wasmPlugins", id)
}

func (s *serviceExtensionsCmds) runSeWasmDelete(cmd *cobra.Command, args []string) error {
	name, err := s.seWasmName(args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := s.inv.clients().NetworkServices(ctx)
	if err != nil {
		return err
	}
	op, err := svc.Projects.Locations.WasmPlugins.Delete(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("deleting wasm plugin: %w", err)
	}
	fmt.Fprintf(s.inv.stdout, "Delete wasm plugin [%s] initiated (operation: %s).\n", args[0], op.Name)
	return emitFormattedTo(s.inv.stdout, op, s.flagSeWasmFormat)
}

// seWasmCall sends a Network Services v1 wasm plugin request as raw JSON.
func (s *serviceExtensionsCmds) seWasmCall(ctx context.Context, method, name string, query url.Values, body, out any) error {
	return s.inv.rawConfigCall(ctx, "https://networkservices.googleapis.com/", method, "v1/"+name, query, body, out)
}

func (s *serviceExtensionsCmds) runSeWasmDescribe(cmd *cobra.Command, args []string) error {
	name, err := s.seWasmName(args[0])
	if err != nil {
		return err
	}
	got := map[string]any{}
	if err := s.seWasmCall(cmd.Context(), http.MethodGet, name, nil, nil, &got); err != nil {
		return fmt.Errorf("describing wasm plugin: %w", err)
	}
	return emitFormattedTo(s.inv.stdout, got, s.flagSeWasmFormat)
}

func (s *serviceExtensionsCmds) runSeWasmExport(cmd *cobra.Command, args []string) error {
	name, err := s.seWasmName(args[0])
	if err != nil {
		return err
	}
	got := map[string]any{}
	if err := s.seWasmCall(cmd.Context(), http.MethodGet, name, nil, nil, &got); err != nil {
		return fmt.Errorf("exporting wasm plugin: %w", err)
	}
	return saveAsYAML(s.flagSeWasmDestination, got)
}

func (s *serviceExtensionsCmds) runSeWasmImport(cmd *cobra.Command, args []string) error {
	parent, err := s.seLocationParent(s.flagSeWasmLocation)
	if err != nil {
		return err
	}
	name, err := s.seWasmName(args[0])
	if err != nil {
		return err
	}
	body := map[string]any{}
	if err := loadYAMLOrJSONInto(s.flagSeWasmSource, &body); err != nil {
		return err
	}
	body["name"] = name
	ctx := cmd.Context()
	op := &networkservices.Operation{}
	if err := s.seWasmCall(ctx, http.MethodGet, name, nil, nil, nil); err != nil {
		if err := s.seWasmCall(ctx, http.MethodPost, parent+"/wasmPlugins", url.Values{"wasmPluginId": {args[0]}}, body, op); err != nil {
			return fmt.Errorf("creating wasm plugin: %w", err)
		}
		fmt.Fprintf(s.inv.stdout, "Create wasm plugin [%s] initiated (operation: %s).\n", args[0], op.Name)
		return emitFormattedTo(s.inv.stdout, op, s.flagSeWasmFormat)
	}
	mask := slices.Sorted(maps.Keys(body))
	if err := s.seWasmCall(ctx, http.MethodPatch, name, url.Values{"updateMask": {joinMask(mask)}}, body, op); err != nil {
		return fmt.Errorf("updating wasm plugin: %w", err)
	}
	fmt.Fprintf(s.inv.stdout, "Update wasm plugin [%s] initiated (operation: %s).\n", args[0], op.Name)
	return emitFormattedTo(s.inv.stdout, op, s.flagSeWasmFormat)
}

func (s *serviceExtensionsCmds) runSeWasmList(cmd *cobra.Command, args []string) error {
	parent, err := s.seLocationParent(s.flagSeWasmLocation)
	if err != nil {
		return err
	}
	q := url.Values{}
	if s.flagSeWasmPageSize > 0 {
		q.Set("pageSize", fmt.Sprint(s.flagSeWasmPageSize))
	}
	all, err := s.inv.rawList(cmd.Context(), "https://networkservices.googleapis.com/", "v1/"+parent+"/wasmPlugins", q, "wasmPlugins")
	if err != nil {
		return fmt.Errorf("listing wasm plugins: %w", err)
	}
	return emitFormattedTo(s.inv.stdout, all, s.flagSeWasmFormat)
}
