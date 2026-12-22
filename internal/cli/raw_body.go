package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"google.golang.org/api/googleapi"
)

// --- Raw request bodies from --config-file (#2186, #2191) ---
//
// Commands that take a request body from --config-file used to decode it
// into the vendored google.golang.org/api structs, which silently dropped
// fields newer than those structs. rawConfigCall sends the file's fields
// as they are, with the generated clients' credentials, logging and
// endpoint options, and decodes the response into a typed value.

// configFileBody reads a --config-file as a JSON object.
func configFileBody(path string) (map[string]any, error) {
	body := map[string]any{}
	if err := loadYAMLOrJSONInto(path, &body); err != nil {
		return nil, err
	}
	return body, nil
}

// rawConfigCall sends body as JSON with method to path (relative to the
// API's endpoint, e.g. "v1/projects/p/...") with query, and decodes the
// response into out. defaultEndpoint is the API's base URL, such as
// https://container.googleapis.com/. Errors from the API are
// *googleapi.Error, as from the generated clients.
func (inv *invocation) rawConfigCall(ctx context.Context, defaultEndpoint, method, path string, query url.Values, body, out any) error {
	client, endpoint, err := inv.clients().RawHTTP(ctx, defaultEndpoint)
	if err != nil {
		return err
	}
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshaling request: %w", err)
	}
	u := googleapi.ResolveRelative(endpoint, path)
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer googleapi.CloseBody(resp)
	if err := googleapi.CheckResponse(resp); err != nil {
		return err
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decoding response: %w", err)
	}
	return nil
}
