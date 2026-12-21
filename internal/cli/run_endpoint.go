package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	runv1 "google.golang.org/api/run/v1"
	runv2 "google.golang.org/api/run/v2"
)

// gcloud-python 594.0.0 promoted regional endpoints to GA for `run deploy`
// and the `jobs`, `revisions`, `services` and `worker-pools` commands
// (@base.RegionalEndpointsSupported, which adds --endpoint-mode). In
// regional or regional-preferred mode they connect through the API map's
// run.REGION.rep.googleapis.com endpoints instead of REGION-run.googleapis.com.

// runEndpointModeGroups returns the run subgroups (and deploy) whose
// commands support regional endpoints. Their `logs` commands don't.
func runEndpointModeGroups() []string {
	return []string{"deploy", "jobs", "revisions", "services", "worker-pools"}
}

// runRegionalEndpointRegions returns the regions with a run regional
// endpoint (v1 and v2) in gcloud-python 594.0.1's API map.
func runRegionalEndpointRegions() []string {
	return []string{
		"africa-south1", "asia-east1", "asia-east2", "asia-northeast1",
		"asia-northeast2", "asia-northeast3", "asia-south1", "asia-south2",
		"asia-southeast1", "asia-southeast2", "asia-southeast3", "asia-southeast4",
		"australia-southeast1", "australia-southeast2", "europe-central2",
		"europe-north1", "europe-north2", "europe-southwest1", "europe-west1",
		"europe-west10", "europe-west12", "europe-west15", "europe-west2",
		"europe-west3", "europe-west4", "europe-west6", "europe-west8",
		"europe-west9", "me-central1", "me-central2", "me-west1",
		"northamerica-northeast1", "northamerica-northeast2", "northamerica-south1",
		"southamerica-east1", "southamerica-west1", "us-central1", "us-central2",
		"us-east1", "us-east4", "us-east5", "us-east7", "us-south1", "us-west1",
		"us-west2", "us-west3", "us-west4", "us-west8",
	}
}

// addRunEndpointModeFlags adds --endpoint-mode to every command in
// runEndpointModeGroups except the logs commands.
func (s *runCmds) addRunEndpointModeFlags() {
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		if c.Name() == "logs" {
			return
		}
		if c.Runnable() {
			addEndpointModeFlag(c, &s.flagRunEndpointMode)
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	for _, c := range s.runCmd.Commands() {
		for _, name := range runEndpointModeGroups() {
			if c.Name() == name {
				walk(c)
			}
		}
	}
}

// runEndpoint returns the Cloud Run endpoint for region, following
// gcloud-python's RegionalConnectionContext and run_util: in regional and
// regional-preferred modes it is the API map's regional endpoint
// (regional-preferred falls back to the global endpoint, "", for a region
// without one), otherwise https://REGION-run.googleapis.com/. An empty region
// selects the global endpoint.
func (s *runCmds) runEndpoint(region string) (string, error) {
	mode, err := s.inv.endpointMode(s.flagRunEndpointMode)
	if err != nil {
		return "", err
	}
	// Validate the mode whatever the region.
	if _, err := regionalEndpoint(mode, "run", region, nil); err != nil {
		return "", err
	}
	if region == "" {
		return "", nil
	}
	if mode == endpointModeRegional || mode == endpointModeRegionalPreferred {
		return regionalEndpoint(mode, "run", region, runRegionalEndpointRegions())
	}
	return fmt.Sprintf("https://%s-run.googleapis.com/", region), nil
}

// runRequireRegionForList returns gcloud-python's error for listing across
// all regions (no --region) when regional endpoints are required, i.e. the
// endpoint mode is regional.
func (s *runCmds) runRequireRegionForList() error {
	mode, err := s.inv.endpointMode(s.flagRunEndpointMode)
	if err != nil {
		return err
	}
	if mode == endpointModeRegional {
		return errors.New("You must specify a region using the `--region` flag when regional endpoints are enabled.")
	}
	return nil
}

// runV2 returns a Cloud Run v2 client for region (see runEndpoint).
func (s *runCmds) runV2(ctx context.Context, region string) (*runv2.Service, error) {
	endpoint, err := s.runEndpoint(region)
	if err != nil {
		return nil, err
	}
	return s.inv.clients().RunV2At(ctx, endpoint)
}

// runV1 returns a Cloud Run v1 client for region (see runEndpoint).
func (s *runCmds) runV1(ctx context.Context, region string) (*runv1.APIService, error) {
	endpoint, err := s.runEndpoint(region)
	if err != nil {
		return nil, err
	}
	return s.inv.clients().RunV1At(ctx, endpoint)
}
