package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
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

// rawConfigCall sends body (if not nil) as JSON with method to path (relative to the
// API's endpoint, e.g. "v1/projects/p/...") with query, and decodes the
// response into out (if not nil). defaultEndpoint is the API's base URL, such as
// https://container.googleapis.com/. Errors from the API are
// *googleapi.Error, as from the generated clients.
func (inv *invocation) rawConfigCall(ctx context.Context, defaultEndpoint, method, path string, query url.Values, body, out any) error {
	client, endpoint, err := inv.clients().RawHTTP(ctx, defaultEndpoint)
	if err != nil {
		return err
	}
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshaling request: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}
	u := googleapi.ResolveRelative(endpoint, path)
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, reqBody)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer googleapi.CloseBody(resp)
	if err := googleapi.CheckResponse(resp); err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decoding response: %w", err)
	}
	return nil
}

// rawList lists the collection at path (e.g. "v1/projects/p/locations/l/things")
// with query, following nextPageToken, and returns the items in the
// response's field.
func (inv *invocation) rawList(ctx context.Context, defaultEndpoint, path string, query url.Values, field string) ([]map[string]any, error) {
	q := url.Values{}
	for k, v := range query {
		q[k] = v
	}
	all := []map[string]any{}
	for {
		var page map[string]any
		if err := inv.rawConfigCall(ctx, defaultEndpoint, http.MethodGet, path, q, nil, &page); err != nil {
			return nil, err
		}
		items, _ := page[field].([]any)
		for _, it := range items {
			if m, ok := it.(map[string]any); ok {
				all = append(all, m)
			}
		}
		next, _ := page["nextPageToken"].(string)
		if next == "" {
			return all, nil
		}
		q.Set("pageToken", next)
	}
}
