package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"google.golang.org/api/container/v1"
	"google.golang.org/api/googleapi"
)

// --- Raw request bodies for container create/update (#2186) ---
//
// `container clusters create|update` and `node-pools create|update` take
// their request body from --config-file. Decoding it into the vendored
// container/v1 structs silently dropped fields newer than those structs,
// such as the cluster scale-to-zero config (gcloud-python 594.0.0),
// kubeletConfig.reservedSystemCpus (590.0.0) and nodeConfigUpdateMode
// (591.0.0). These commands now send the file's fields as they are, and
// decode only the returned Operation.

// ctnConfigFileBody reads --config-file as a JSON object.
func ctnConfigFileBody(path string) (map[string]any, error) {
	body := map[string]any{}
	if err := loadYAMLOrJSONInto(path, &body); err != nil {
		return nil, err
	}
	return body, nil
}

// ctnRawOperation sends body with method to the Container API v1 path (a
// resource name such as projects/p/locations/l/clusters/c, plus any
// collection suffix) and returns the Operation it starts.
func (s *containerCmds) ctnRawOperation(ctx context.Context, method, path string, body any) (*container.Operation, error) {
	client, endpoint, err := s.inv.clients().RawHTTP(ctx, "https://container.googleapis.com/")
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, method, googleapi.ResolveRelative(endpoint, "v1/"+path), bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer googleapi.CloseBody(resp)
	if err := googleapi.CheckResponse(resp); err != nil {
		return nil, err
	}
	op := &container.Operation{}
	if err := json.NewDecoder(resp.Body).Decode(op); err != nil {
		return nil, fmt.Errorf("decoding operation: %w", err)
	}
	return op, nil
}
