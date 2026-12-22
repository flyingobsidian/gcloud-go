package cli

import (
	"context"

	"google.golang.org/api/container/v1"
)

// `container clusters create|update` and `node-pools create|update` send
// their --config-file body unchanged (#2186), so fields the vendored
// container/v1 structs lack get through: the cluster scale-to-zero config
// (gcloud-python 594.0.0), kubeletConfig.reservedSystemCpus (590.0.0),
// nodeConfigUpdateMode (591.0.0) and others.

// ctnConfigFileBody reads --config-file as a JSON object.
func ctnConfigFileBody(path string) (map[string]any, error) {
	return configFileBody(path)
}

// ctnRawOperation sends body with method to the Container API v1 path (a
// resource name such as projects/p/locations/l/clusters/c, plus any
// collection suffix) and returns the Operation it starts.
func (s *containerCmds) ctnRawOperation(ctx context.Context, method, path string, body any) (*container.Operation, error) {
	op := &container.Operation{}
	if err := s.inv.rawConfigCall(ctx, "https://container.googleapis.com/", method, "v1/"+path, nil, body, op); err != nil {
		return nil, err
	}
	return op, nil
}
