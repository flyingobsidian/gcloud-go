package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	agentidentity "google.golang.org/api/agentidentity/v1"
)

// --- gcloud agent-identity auth-providers query / query-workloads / revoke-authorization (#2390) ---
//
// GA GENERIC commands from gcloud-python (_query_ga.yaml,
// _query_workloads_ga.yaml, _revoke_authorization_ga.yaml). The response
// lists are repeated strings, not messages, so gcloud-python treats them as
// unpaginated: no paging flags, one call, and the raw response is printed.

func (g *agentIdentityCmds) newAgentIdentityQueryCmds() {
	g.aiAPQueryCmd = &cobra.Command{
		Use: "query", Short: "Query auth providers used by a workload",
		Long: "Query what auth providers are used by a given workload identifier.",
		Example: "  To query auth providers used by workload 'my-workload' in location 'us-central1' and project 'my-project', run:\n\n" +
			"    $ gcloud agent-identity auth-providers query --location=us-central1 --project=my-project --workload-id=my-workload",
		Args: cobra.NoArgs, RunE: g.runAIAPQuery,
	}
	g.aiAPQueryWorkloadsCmd = &cobra.Command{
		Use: "query-workloads AUTH_PROVIDER", Short: "Query workloads using an auth provider",
		Long: "Query what workloads are using a given auth provider.",
		Example: "  To query workloads using auth provider 'my-auth-provider' in location 'us-central1' and project 'my-project', run:\n\n" +
			"    $ gcloud agent-identity auth-providers query-workloads my-auth-provider --location=us-central1 --project=my-project",
		Args: cobra.ExactArgs(1), RunE: g.runAIAPQueryWorkloads,
	}
	g.aiAPRevokeAuthzCmd = &cobra.Command{
		Use: "revoke-authorization AUTH_PROVIDER", Short: "Revoke authorization for a user on an auth provider",
		Long: "Revoke authorization for a user on an auth provider.",
		Example: "  To revoke authorization for user 'my-user' on auth provider 'my-auth-provider' in location 'global' and project 'my-project', run:\n\n" +
			"    $ gcloud agent-identity auth-providers revoke-authorization my-auth-provider --user-id=my-user --location=global --project=my-project",
		Args: cobra.ExactArgs(1), RunE: g.runAIAPRevokeAuthz,
	}
}

func (g *agentIdentityCmds) initAgentIdentityQuery() {
	g.aiAPQueryCmd.Flags().StringVar(&g.flagAIWorkloadID, "workload-id", "", "The workload identifier to filter by (required)")
	_ = g.aiAPQueryCmd.MarkFlagRequired("workload-id")
	g.aiAPRevokeAuthzCmd.Flags().StringVar(&g.flagAIUserID, "user-id", "",
		"The identity of the user to revoke authorization for (required)")
	_ = g.aiAPRevokeAuthzCmd.MarkFlagRequired("user-id")
}

// runAIAPQuery calls authProviders.query on the location parent.
func (g *agentIdentityCmds) runAIAPQuery(cmd *cobra.Command, args []string) error {
	parent, err := g.aiParentLocation()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := g.aiService(ctx)
	if err != nil {
		return err
	}
	resp, err := svc.Projects.Locations.AuthProviders.Query(parent).WorkloadId(g.flagAIWorkloadID).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("querying auth providers: %w", err)
	}
	return g.aiEmitResponse(resp)
}

// runAIAPQueryWorkloads calls authProviders.queryWorkloads.
func (g *agentIdentityCmds) runAIAPQueryWorkloads(cmd *cobra.Command, args []string) error {
	name, err := g.aiAuthProviderName(args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := g.aiService(ctx)
	if err != nil {
		return err
	}
	resp, err := svc.Projects.Locations.AuthProviders.QueryWorkloads(name).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("querying workloads: %w", err)
	}
	return g.aiEmitResponse(resp)
}

// runAIAPRevokeAuthz calls authProviders.revokeAuthorization. The response is
// empty, which gcloud-python prints as {}.
func (g *agentIdentityCmds) runAIAPRevokeAuthz(cmd *cobra.Command, args []string) error {
	name, err := g.aiAuthProviderName(args[0])
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	svc, err := g.aiService(ctx)
	if err != nil {
		return err
	}
	req := &agentidentity.RevokeAuthorizationRequest{UserId: g.flagAIUserID}
	resp, err := svc.Projects.Locations.AuthProviders.RevokeAuthorization(name, req).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("revoking authorization: %w", err)
	}
	return g.aiEmitResponse(resp)
}

// aiEmitResponse prints resp in --format. The default yaml format uses
// gcloud-python's layout (sequences at their parent key's indent; an empty
// response is {}).
func (g *agentIdentityCmds) aiEmitResponse(resp any) error {
	if g.flagAIFormat != "" && g.flagAIFormat != "yaml" {
		return emitFormattedTo(g.inv.stdout, resp, g.flagAIFormat)
	}
	data, err := json.Marshal(resp)
	if err != nil {
		return err
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	return emitPyYAML(g.inv.stdout, m)
}
