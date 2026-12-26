package cli

import (
	"context"
	"encoding/json"
	"regexp"

	"github.com/spf13/cobra"
	networkmanagement "google.golang.org/api/networkmanagement/v1"
)

// --- connectivity-tests create|update raw bodies (#2192) ---
//
// The vendored networkmanagement/v1 Endpoint (google.golang.org/api v0.307)
// has no datastreamPrivateConnection (gcloud-python 593.0.0), so decoding
// --config-from-file into it dropped the field. The commands now send the
// test as a JSON object: the file's fields, overlaid with the flags.

// nmPrivateConnectionRE is gcloud-python's _PRIVATE_CONNECTION_PATTERN.
var nmPrivateConnectionRE = regexp.MustCompile(`^projects/(?:[a-z][a-z0-9-\.:]*[a-z0-9])/locations/[-\w]+/privateConnections/[-\w]+`)

// nmCloudRunRevisionRE is the revision pattern of gcloud-python's
// ValidateCloudRunRevisionsURIs.
var nmCloudRunRevisionRE = regexp.MustCompile(`^projects/(?:[a-z][a-z0-9-\.:]*[a-z0-9])/locations/[-\w]+/revisions/[-\w]+`)

// nmDatastreamFlags holds --source-datastream-private-connection and
// --destination-cloud-run-revision (596.0.0, #2371) and, on update, their
// --clear-* flags. Both are endpoint fields the vendored client lacks.
type nmDatastreamFlags struct {
	conn  string
	clear bool

	runRevision      string
	clearRunRevision bool
}

func addNMDatastreamFlags(c *cobra.Command, f *nmDatastreamFlags, withClear bool) {
	c.Flags().StringVar(&f.conn, "source-datastream-private-connection", "",
		"Datastream private connection URI as the source endpoint.")
	c.Flags().StringVar(&f.runRevision, "destination-cloud-run-revision", "",
		"Cloud Run revision URI as the destination endpoint. Only Cloud Run worker pool revisions are supported as destination endpoints.")
	if withClear {
		c.Flags().BoolVar(&f.clear, "clear-source-datastream-private-connection", false,
			"Clear existing source Datastream private connection.")
		c.Flags().BoolVar(&f.clearRunRevision, "clear-destination-cloud-run-revision", false,
			"Clear existing destination Cloud Run revision.")
	}
}

// validate mirrors the update command's mutex group and gcloud-python's
// ValidateDatastreamPrivateConnectionsURIs.
func (f *nmDatastreamFlags) validate(cmd *cobra.Command) error {
	set := cmd.Flags().Changed("source-datastream-private-connection")
	if set && f.clear {
		return verbatimErrorf("argument --clear-source-datastream-private-connection: At most one of --clear-source-datastream-private-connection | --source-datastream-private-connection can be specified.")
	}
	if set && !nmPrivateConnectionRE.MatchString(f.conn) {
		return verbatimErrorf("Invalid value for flag source_datastream_private_connection: %s\n"+
			"Expected Datastream private connection in the following format:\n"+
			"  projects/my-project/locations/location/privateConnections/my-connection", f.conn)
	}
	runSet := cmd.Flags().Changed("destination-cloud-run-revision")
	if runSet && f.clearRunRevision {
		return verbatimErrorf("argument --clear-destination-cloud-run-revision: At most one of --clear-destination-cloud-run-revision | --destination-cloud-run-revision can be specified.")
	}
	if runSet && !nmCloudRunRevisionRE.MatchString(f.runRevision) {
		return verbatimErrorf("Invalid value for flag destination_cloud_run_revision: %s\n"+
			"Expected Cloud Run revision in the following format:\n"+
			"  projects/my-project/locations/location/revisions/my-revision", f.runRevision)
	}
	return nil
}

// nmTestBody returns the connectivity test to send: --config-from-file's
// fields (if any), overlaid with the fields the flags set, and the
// Datastream source endpoint.
func (s *networkManagementCmds) nmTestBody(cmd *cobra.Command, ds *nmDatastreamFlags) (map[string]any, error) {
	body := map[string]any{}
	if s.flagNMFile != "" {
		var err error
		if body, err = configFileBody(s.flagNMFile); err != nil {
			return nil, err
		}
	}
	data, err := json.Marshal(s.buildConnectivityTest(nil))
	if err != nil {
		return nil, err
	}
	var flags map[string]any
	if err := json.Unmarshal(data, &flags); err != nil {
		return nil, err
	}
	for k, v := range flags {
		if sub, ok := v.(map[string]any); ok && (k == "source" || k == "destination") {
			nmEndpoint(body, k, func(e map[string]any) {
				for ek, ev := range sub {
					e[ek] = ev
				}
			})
			continue
		}
		body[k] = v
	}
	switch {
	case cmd.Flags().Changed("source-datastream-private-connection"):
		nmEndpoint(body, "source", func(e map[string]any) { e["datastreamPrivateConnection"] = ds.conn })
	case ds.clear:
		nmEndpoint(body, "source", func(e map[string]any) { e["datastreamPrivateConnection"] = "" })
	}
	switch {
	case cmd.Flags().Changed("destination-cloud-run-revision"):
		nmEndpoint(body, "destination", func(e map[string]any) {
			e["cloudRunRevision"] = map[string]any{"uri": ds.runRevision}
		})
	case ds.clearRunRevision:
		// Python clears the message and names it in the update mask.
		nmEndpoint(body, "destination", func(e map[string]any) { delete(e, "cloudRunRevision") })
	}
	return body, nil
}

// nmEndpoint applies edit to body's endpoint key ("source" or
// "destination"), creating it if needed.
func nmEndpoint(body map[string]any, key string, edit func(map[string]any)) {
	e, _ := body[key].(map[string]any)
	if e == nil {
		e = map[string]any{}
		body[key] = e
	}
	edit(e)
}

// nmRawOperation sends a connectivity test with method to the Network
// Management API v1 path and returns the operation it starts.
func (s *networkManagementCmds) nmRawOperation(ctx context.Context, method, path string, query map[string]string, body any) (*networkmanagement.Operation, error) {
	q := make(map[string][]string, len(query))
	for k, v := range query {
		q[k] = []string{v}
	}
	op := &networkmanagement.Operation{}
	if err := s.inv.rawConfigCall(ctx, "https://networkmanagement.googleapis.com/", method, "v1/"+path, q, body, op); err != nil {
		return nil, err
	}
	return op, nil
}
