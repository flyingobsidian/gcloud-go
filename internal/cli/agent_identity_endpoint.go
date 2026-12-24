package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	agentidentity "google.golang.org/api/agentidentity/v1"
)

// --- gcloud agent-identity regional endpoints and resolve-authorization (#2319) ---
//
// gcloud-python 595.0.0 marks every agent-identity command
// regional_endpoint_compatibility: SUPPORTED, which adds --endpoint-mode
// (see regionalEndpoint), and 596.0.0 promotes
// `auth-providers resolve-authorization` to GA.

// aiRegionalEndpointRegions returns the locations gcloud-python 596.0.2's
// API map lists regional endpoints for, for agentidentity.
func aiRegionalEndpointRegions() []string {
	return []string{"us", "eu", "us-central1", "us-east1", "us-east4", "us-east7", "us-west1", "us-west8"}
}

// aiEndpointFor returns the agentidentity endpoint selected by flagMode (or
// the regional/endpoint_mode property) for location, or "" for the global
// endpoint.
func (g *agentIdentityCmds) aiEndpointFor(flagMode, location string) (string, error) {
	mode, err := g.inv.endpointMode(flagMode)
	if err != nil {
		return "", err
	}
	return regionalEndpoint(mode, "agentidentity", location, aiRegionalEndpointRegions())
}

// aiService returns an agentidentity client for the endpoint selected for
// --location.
func (g *agentIdentityCmds) aiService(ctx context.Context) (*agentidentity.Service, error) {
	endpoint, err := g.aiEndpointFor(g.flagAIEndpointMode, g.flagAILocation)
	if err != nil {
		return nil, err
	}
	return g.inv.clients().AgentIdentityAt(ctx, endpoint)
}

// runAIAPResolveAuthz calls authProviders.resolveAuthorization, which the
// vendored agentidentity v1 client lacks, as raw REST.
func (g *agentIdentityCmds) runAIAPResolveAuthz(cmd *cobra.Command, args []string) error {
	name, err := g.aiAuthProviderName(args[0])
	if err != nil {
		return err
	}
	endpoint, err := g.aiEndpointFor(g.flagAIEndpointMode, g.flagAILocation)
	if err != nil {
		return err
	}
	if endpoint == "" {
		endpoint = "https://agentidentity.googleapis.com/"
	}
	var resp struct {
		Authorization string `json:"authorization,omitempty"`
	}
	body := map[string]any{"clientUserId": g.flagAIClientUserID}
	if err := g.inv.rawConfigCall(cmd.Context(), endpoint, "POST", "v1/"+name+":resolveAuthorization", nil, body, &resp); err != nil {
		return fmt.Errorf("resolving authorization: %w", err)
	}
	return emitFormattedTo(g.inv.stdout, resp, g.flagAIFormat)
}
