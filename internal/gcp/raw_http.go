package gcp

import (
	"context"
	"fmt"
	"net/http"

	"google.golang.org/api/option"
	"google.golang.org/api/option/internaloption"
	htransport "google.golang.org/api/transport/http"
)

// RawHTTP returns an HTTP client that authenticates and logs requests the
// way c's generated clients do, plus the base URL to call:
// defaultEndpoint, unless c.Options override the endpoint (for example to
// point at a test server).
//
// It is for requests whose bodies the vendored generated clients can't
// express, such as fields newer than their structs.
func (c *Clients) RawHTTP(ctx context.Context, defaultEndpoint string) (*http.Client, string, error) {
	ts, err := c.Tokens.TokenSource(ctx, c.Account, cloudPlatformScope)
	if err != nil {
		return nil, "", fmt.Errorf("obtaining credentials: %w", err)
	}
	opts, err := withRequestLogging(ctx, c.DebugOut, option.WithTokenSource(ts))
	if err != nil {
		return nil, "", err
	}
	opts = append(opts,
		internaloption.WithDefaultEndpoint(defaultEndpoint),
		internaloption.EnableNewAuthLibrary(),
	)
	return htransport.NewClient(ctx, append(opts, c.Options...)...)
}
