package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/spf13/cobra"
	cloudbuild "google.golang.org/api/cloudbuild/v1"
)

// --- builds worker-pools --worker-ranked-machine-series (#2333) ---
//
// gcloud-python 596.0.0 adds --worker-ranked-machine-series to
// `worker-pools create|update` and --clear-worker-ranked-machine-series to
// update. The vendored cloudbuild v1 client has no
// WorkerConfig.RankedMachineSeries, so a create or update that sets it is
// sent as raw REST with the field added to the body.

// buildsWPRankedMachineSeriesMask is the update-mask path for the ranked
// machine series.
const buildsWPRankedMachineSeriesMask = "privatePoolV1Config.workerConfig.rankedMachineSeries"

func (s *buildsCmds) addBuildsWPRankedMachineSeriesFlags() {
	help := "Ordered, comma-separated list of Compute Engine machine series to consider when provisioning " +
		"workers, from highest to lowest priority (for example, `e,n,c`): e (cost-optimized machines such as E2), " +
		"n (general-purpose machines such as N4), c (performance-optimized machines such as C4)."
	s.buildsWPCreateCmd.Flags().StringSliceVar(&s.flagBuildsWPRankedSeries, "worker-ranked-machine-series", nil,
		help+" If unspecified, Cloud Build uses a sensible default.")
	s.buildsWPUpdateCmd.Flags().StringSliceVar(&s.flagBuildsWPRankedSeries, "worker-ranked-machine-series", nil, help)
	s.buildsWPUpdateCmd.Flags().BoolVar(&s.flagBuildsWPClearRankedSeries, "clear-worker-ranked-machine-series", false,
		"Clear the ranked machine series list and revert to the Cloud Build default.")
	s.buildsWPUpdateCmd.MarkFlagsMutuallyExclusive("worker-ranked-machine-series", "clear-worker-ranked-machine-series")
}

// buildsRankedMachineSeries is workerpool_flags.ParseRankedMachineSeries with
// the ArgList(element_type=str.lower, min_length=1, choices=...) checks.
func buildsRankedMachineSeries(values []string) ([]string, error) {
	enums := map[string]string{"e": "MACHINE_SERIES_E", "n": "MACHINE_SERIES_N", "c": "MACHINE_SERIES_C"}
	if len(values) == 0 {
		return nil, fmt.Errorf("argument --worker-ranked-machine-series: not enough args")
	}
	out := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.ToLower(v)
		e, ok := enums[v]
		if !ok {
			return nil, fmt.Errorf("argument --worker-ranked-machine-series: %s must be one of [e, n, c]", v)
		}
		out = append(out, e)
	}
	return out, nil
}

// buildsWPRankedSeriesBody returns the ranked machine series to send (an
// empty list when clearing) and whether either flag was given.
func (s *buildsCmds) buildsWPRankedSeriesBody(cmd *cobra.Command) ([]string, bool, error) {
	if f := cmd.Flags().Lookup("clear-worker-ranked-machine-series"); f != nil && f.Changed && s.flagBuildsWPClearRankedSeries {
		return []string{}, true, nil
	}
	if !cmd.Flags().Changed("worker-ranked-machine-series") {
		return nil, false, nil
	}
	series, err := buildsRankedMachineSeries(s.flagBuildsWPRankedSeries)
	return series, true, err
}

// buildsWPRawBody converts wp to a JSON object and sets
// privatePoolV1Config.workerConfig.rankedMachineSeries to series.
func buildsWPRawBody(wp *cloudbuild.WorkerPool, series []string) (map[string]any, error) {
	data, err := json.Marshal(wp)
	if err != nil {
		return nil, err
	}
	body := map[string]any{}
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, err
	}
	ppc, _ := body["privatePoolV1Config"].(map[string]any)
	if ppc == nil {
		ppc = map[string]any{}
		body["privatePoolV1Config"] = ppc
	}
	wc, _ := ppc["workerConfig"].(map[string]any)
	if wc == nil {
		wc = map[string]any{}
		ppc["workerConfig"] = wc
	}
	wc["rankedMachineSeries"] = series
	return body, nil
}

// buildsWPRawCall sends a worker pool create (POST) or patch (PATCH) with
// body as raw REST and returns the operation.
func (s *buildsCmds) buildsWPRawCall(ctx context.Context, method, path string, query url.Values, body map[string]any) (*cloudbuild.Operation, error) {
	op := &cloudbuild.Operation{}
	if err := s.inv.rawConfigCall(ctx, "https://cloudbuild.googleapis.com/", method, "v1/"+path, query, body, op); err != nil {
		return nil, err
	}
	return op, nil
}

// buildsWPCreateOp creates the pool, over raw REST when series is set.
func (s *buildsCmds) buildsWPCreateOp(ctx context.Context, svc *cloudbuild.Service, parent, id string, wp *cloudbuild.WorkerPool, series []string, rawSeries bool) (*cloudbuild.Operation, error) {
	if !rawSeries {
		return svc.Projects.Locations.WorkerPools.Create(parent, wp).WorkerPoolId(id).Context(ctx).Do()
	}
	body, err := buildsWPRawBody(wp, series)
	if err != nil {
		return nil, err
	}
	return s.buildsWPRawCall(ctx, http.MethodPost, parent+"/workerPools", url.Values{"workerPoolId": {id}}, body)
}

// buildsWPPatchOp updates the pool, over raw REST when series is set.
func (s *buildsCmds) buildsWPPatchOp(ctx context.Context, svc *cloudbuild.Service, name, mask string, wp *cloudbuild.WorkerPool, series []string, rawSeries bool) (*cloudbuild.Operation, error) {
	if !rawSeries {
		return svc.Projects.Locations.WorkerPools.Patch(name, wp).UpdateMask(mask).Context(ctx).Do()
	}
	body, err := buildsWPRawBody(wp, series)
	if err != nil {
		return nil, err
	}
	return s.buildsWPRawCall(ctx, http.MethodPatch, name, url.Values{"updateMask": {mask}}, body)
}

// buildsWPAddRankedSeriesMask adds the ranked machine series path to fields
// unless privatePoolV1Config or its workerConfig already covers it.
func buildsWPAddRankedSeriesMask(fields []string) []string {
	for _, f := range fields {
		switch f {
		case "privatePoolV1Config", "privatePoolV1Config.workerConfig", buildsWPRankedMachineSeriesMask:
			return fields
		}
	}
	return append(fields, buildsWPRankedMachineSeriesMask)
}
