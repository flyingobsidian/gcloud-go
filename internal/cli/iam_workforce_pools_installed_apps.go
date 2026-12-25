package cli

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// --- gcloud iam workforce-pools installed-apps (#2344) ---
//
// gcloud-python 595.0.0 adds the declarative `iam workforce-pools
// installed-apps create|delete|describe|list|undelete|update` commands over
// iam.locations.workforcePools.installedApps. The vendored iam v1 client has
// no installedApps service, so the calls are raw REST. Every method returns
// the WorkforcePoolInstalledApp directly (no operation).

const iamDefaultEndpoint = "https://iam.googleapis.com/"

// iamWpIACmds holds the installed-apps flag values.
type iamWpIACmds struct {
	location, pool, clientID, displayName, description string
	allScopes, showDeleted                             bool
	pageSize                                           int64
}

func (s *iamCmds) initIamWorkforcePoolsInstalledApps() {
	f := &s.iamWpIA
	g := &cobra.Command{Use: "installed-apps", Short: "Create and manage Workforce Pool Installed Apps"}
	create := &cobra.Command{Use: "create INSTALLED_APP", Short: "Create a workforce pool installed app.",
		Args: cobra.ExactArgs(1), RunE: s.runIamWpIACreate}
	del := &cobra.Command{Use: "delete INSTALLED_APP", Short: "Delete a workforce pool installed app.",
		Args: cobra.ExactArgs(1), RunE: s.runIamWpIADelete}
	describe := &cobra.Command{Use: "describe INSTALLED_APP", Short: "Describe a workforce pool installed app.",
		Args: cobra.ExactArgs(1), RunE: s.runIamWpIADescribe}
	list := &cobra.Command{Use: "list", Short: "List workforce pool installed apps.",
		Args: cobra.NoArgs, RunE: s.runIamWpIAList}
	undelete := &cobra.Command{Use: "undelete INSTALLED_APP", Short: "Undelete a workforce pool installed app.",
		Args: cobra.ExactArgs(1), RunE: s.runIamWpIAUndelete}
	update := &cobra.Command{Use: "update INSTALLED_APP", Short: "Update a workforce pool installed app.",
		Args: cobra.ExactArgs(1), RunE: s.runIamWpIAUpdate}
	all := []*cobra.Command{create, del, describe, list, undelete, update}
	for _, c := range all {
		c.Flags().StringVar(&f.location, "location", "", "The location for the workforce pool installed app.")
		c.Flags().StringVar(&f.pool, "workforce-pool", "", "The ID of the workforce pool.")
	}
	create.Flags().StringVar(&f.clientID, "client-id", "", "OAuth client ID of the app to be installed.")
	_ = create.MarkFlagRequired("client-id")
	for _, c := range []*cobra.Command{create, update} {
		c.Flags().BoolVar(&f.allScopes, "all-scopes-granted", false,
			"Whether all scopes supported by Workforce Identity Federation are granted for the installed app.")
		c.Flags().StringVar(&f.displayName, "display-name", "",
			"Display name for the workforce pool installed app. Cannot exceed 32 characters in length.")
		c.Flags().StringVar(&f.description, "description", "",
			"Description of the workforce pool installed app. Cannot exceed 256 characters in length.")
	}
	_ = create.MarkFlagRequired("all-scopes-granted")
	list.Flags().BoolVar(&f.showDeleted, "show-deleted", false,
		"Show soft-deleted workforce pool installed apps by specifying this flag.")
	list.Flags().Int64Var(&f.pageSize, "page-size", 0, "The maximum number of resources to list per page.")
	g.AddCommand(all...)
	s.iamWorkforcePoolsCmd.AddCommand(g)
}

// iamWpPoolName resolves the workforce pool from --workforce-pool and
// --location, which may also be a full locations/L/workforcePools/P name.
func (s *iamCmds) iamWpIAPoolName(kind string) (string, error) {
	f := s.iamWpIA
	if strings.HasPrefix(f.pool, "locations/") {
		return f.pool, nil
	}
	for _, a := range []struct{ v, name string }{{f.location, "location"}, {f.pool, "workforce_pool"}} {
		if a.v == "" {
			return "", fmt.Errorf("Error parsing [%s]. The [%s] resource is not properly specified. Failed to find attribute [%s].",
				kind, strings.ReplaceAll(kind, "_", " "), a.name)
		}
	}
	return "locations/" + f.location + "/workforcePools/" + f.pool, nil
}

// iamWpIAName resolves INSTALLED_APP to its resource name and ID.
func (s *iamCmds) iamWpIAName(arg string) (string, string, error) {
	if strings.HasPrefix(arg, "locations/") {
		return arg, arg[strings.LastIndex(arg, "/")+1:], nil
	}
	pool, err := s.iamWpIAPoolName("installed_app")
	if err != nil {
		return "", "", err
	}
	return pool + "/installedApps/" + arg, arg, nil
}

func (s *iamCmds) iamWpIACall(cmd *cobra.Command, method, path string, query url.Values, body any) (map[string]any, error) {
	var out map[string]any
	err := s.inv.rawConfigCall(cmd.Context(), iamDefaultEndpoint, method, "v1/"+path, query, body, &out)
	return out, err
}

// iamWpIABody returns the WorkforcePoolInstalledApp fields set on cmd and
// their update-mask paths.
func (s *iamCmds) iamWpIABody(cmd *cobra.Command) (map[string]any, []string) {
	f := s.iamWpIA
	body := map[string]any{}
	var mask []string
	if cmd.Flags().Changed("display-name") {
		body["displayName"] = f.displayName
		mask = append(mask, "displayName")
	}
	if cmd.Flags().Changed("description") {
		body["description"] = f.description
		mask = append(mask, "description")
	}
	if cmd.Flags().Changed("all-scopes-granted") {
		body["allScopesGranted"] = f.allScopes
		mask = append(mask, "allScopesGranted")
	}
	return body, mask
}

func (s *iamCmds) runIamWpIACreate(cmd *cobra.Command, args []string) error {
	if strings.Contains(args[0], "/") {
		return fmt.Errorf("Invalid value for [INSTALLED_APP]: must be an installed app ID")
	}
	pool, err := s.iamWpIAPoolName("installed_app")
	if err != nil {
		return err
	}
	body, _ := s.iamWpIABody(cmd)
	body["appMetadata"] = map[string]any{"clientId": s.iamWpIA.clientID}
	got, err := s.iamWpIACall(cmd, http.MethodPost, pool+"/installedApps",
		url.Values{"workforcePoolInstalledAppId": {args[0]}}, body)
	if err != nil {
		return err
	}
	fmt.Fprintf(s.inv.stderr, "Created workforce pool installed app [%s].\n", args[0])
	return s.inv.emit(got)
}

func (s *iamCmds) runIamWpIADelete(cmd *cobra.Command, args []string) error {
	name, id, err := s.iamWpIAName(args[0])
	if err != nil {
		return err
	}
	got, err := s.iamWpIACall(cmd, http.MethodDelete, name, nil, nil)
	if err != nil {
		return err
	}
	fmt.Fprintf(s.inv.stderr, "Deleted workforce pool installed app [%s].\n", id)
	// A delete is a SilentCommand: no stdout unless --format.
	if s.inv.flags.format != "" {
		return s.inv.emit(got)
	}
	return nil
}

func (s *iamCmds) runIamWpIADescribe(cmd *cobra.Command, args []string) error {
	name, _, err := s.iamWpIAName(args[0])
	if err != nil {
		return err
	}
	got, err := s.iamWpIACall(cmd, http.MethodGet, name, nil, nil)
	if err != nil {
		return err
	}
	return s.inv.emit(got)
}

func (s *iamCmds) runIamWpIAList(cmd *cobra.Command, args []string) error {
	pool, err := s.iamWpIAPoolName("workforce_pool")
	if err != nil {
		return err
	}
	q := url.Values{}
	if s.iamWpIA.showDeleted {
		q.Set("showDeleted", "true")
	}
	if s.iamWpIA.pageSize > 0 {
		q.Set("pageSize", strconv.FormatInt(s.iamWpIA.pageSize, 10))
	}
	items, err := s.inv.rawList(cmd.Context(), iamDefaultEndpoint, "v1/"+pool+"/installedApps", q, "workforcePoolInstalledApps")
	if err != nil {
		return err
	}
	if items == nil {
		items = []map[string]any{}
	}
	return s.inv.emit(items)
}

func (s *iamCmds) runIamWpIAUndelete(cmd *cobra.Command, args []string) error {
	name, _, err := s.iamWpIAName(args[0])
	if err != nil {
		return err
	}
	got, err := s.iamWpIACall(cmd, http.MethodPost, name+":undelete", nil, map[string]any{})
	if err != nil {
		return err
	}
	return s.inv.emit(got)
}

func (s *iamCmds) runIamWpIAUpdate(cmd *cobra.Command, args []string) error {
	name, id, err := s.iamWpIAName(args[0])
	if err != nil {
		return err
	}
	body, mask := s.iamWpIABody(cmd)
	q := url.Values{}
	if len(mask) > 0 {
		q.Set("updateMask", strings.Join(mask, ","))
	}
	got, err := s.iamWpIACall(cmd, http.MethodPatch, name, q, body)
	if err != nil {
		return err
	}
	fmt.Fprintf(s.inv.stderr, "Updated workforce pool installed app [%s].\n", id)
	// An update is a SilentCommand: no stdout unless --format.
	if s.inv.flags.format != "" {
		return s.inv.emit(got)
	}
	return nil
}
