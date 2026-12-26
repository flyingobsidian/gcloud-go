package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestNMConnectivityTestDatastream checks --source-datastream-private-connection
// and its clear flag (#2192), and that --config-from-file fields the vendored
// structs lack are sent unchanged.
func TestNMConnectivityTestDatastream(t *testing.T) {
	type call struct {
		method, path, query string
		body                map[string]any
	}
	var got []call
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		c := call{method: r.Method, path: r.URL.Path, query: r.URL.Query().Encode()}
		if err := json.Unmarshal(data, &c.body); err != nil {
			t.Errorf("request body %q: %v", data, err)
		}
		got = append(got, c)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"name":"projects/p/locations/global/operations/op1"}`))
	})
	newInv := newFakeAPIFactory(t, api)
	file := filepath.Join(t.TempDir(), "t.yaml")
	if err := os.WriteFile(file, []byte("source:\n  datastreamPrivateConnection: projects/p/locations/l/privateConnections/f\ndestination:\n  ipAddress: 10.0.0.2\n"), 0600); err != nil {
		t.Fatal(err)
	}
	const conn = "projects/my-project/locations/us-central1/privateConnections/c1"
	const rev = "projects/my-project/locations/us-central1/revisions/pool-00001-abc"
	const tests = "/v1/projects/p/locations/global/connectivityTests"
	for _, tc := range []struct {
		name string
		args []string
		want call
	}{
		{"create", []string{"create", "t1", "--source-datastream-private-connection", conn, "--destination-ip-address", "10.0.0.1"},
			call{http.MethodPost, tests, "testId=t1", map[string]any{
				"source":      map[string]any{"datastreamPrivateConnection": conn},
				"destination": map[string]any{"ipAddress": "10.0.0.1"},
			}}},
		{"create from file", []string{"create", "t1", "--config-from-file", file, "--destination-ip-address", "10.0.0.1"},
			call{http.MethodPost, tests, "testId=t1", map[string]any{
				"source":      map[string]any{"datastreamPrivateConnection": "projects/p/locations/l/privateConnections/f"},
				"destination": map[string]any{"ipAddress": "10.0.0.1"},
			}}},
		{"update", []string{"update", "t1", "--source-datastream-private-connection", conn},
			call{http.MethodPatch, tests + "/t1", "updateMask=source.datastreamPrivateConnection", map[string]any{
				"source": map[string]any{"datastreamPrivateConnection": conn},
			}}},
		{"clear", []string{"update", "t1", "--clear-source-datastream-private-connection"},
			call{http.MethodPatch, tests + "/t1", "updateMask=source.datastreamPrivateConnection", map[string]any{
				"source": map[string]any{"datastreamPrivateConnection": ""},
			}}},
		{"create cloud run destination", []string{"create", "t1", "--source-ip-address", "10.0.0.1", "--destination-cloud-run-revision", rev},
			call{http.MethodPost, tests, "testId=t1", map[string]any{
				"source":      map[string]any{"ipAddress": "10.0.0.1"},
				"destination": map[string]any{"cloudRunRevision": map[string]any{"uri": rev}},
			}}},
		{"update cloud run destination", []string{"update", "t1", "--destination-cloud-run-revision", rev},
			call{http.MethodPatch, tests + "/t1", "updateMask=destination.cloudRunRevision.uri", map[string]any{
				"destination": map[string]any{"cloudRunRevision": map[string]any{"uri": rev}},
			}}},
		{"clear cloud run destination", []string{"update", "t1", "--clear-destination-cloud-run-revision"},
			call{http.MethodPatch, tests + "/t1", "updateMask=destination.cloudRunRevision", map[string]any{
				"destination": map[string]any{},
			}}},
		{"update from file", []string{"update", "t1", "--config-from-file", file},
			call{http.MethodPatch, tests + "/t1", "updateMask=destination%2Csource", map[string]any{
				"source":      map[string]any{"datastreamPrivateConnection": "projects/p/locations/l/privateConnections/f"},
				"destination": map[string]any{"ipAddress": "10.0.0.2"},
			}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got = nil
			inv, _, _ := newInv()
			args := append([]string{"network-management", "connectivity-tests"}, tc.args...)
			if err := runInvocation(inv, append(args, "--project", "p")...); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, []call{tc.want}) {
				t.Errorf("requests = %+v\nwant       %+v", got, []call{tc.want})
			}
		})
	}
}

func TestNMConnectivityTestDatastreamErrors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"create", "t1", "--source-datastream-private-connection", "bad"},
			"ERROR: (gcloud.network-management.connectivity-tests.create) Invalid value for flag source_datastream_private_connection: bad\n" +
				"Expected Datastream private connection in the following format:\n" +
				"  projects/my-project/locations/location/privateConnections/my-connection"},
		{[]string{"update", "t1", "--source-datastream-private-connection", "projects/my-project/locations/l/privateConnections/c", "--clear-source-datastream-private-connection"},
			"ERROR: (gcloud.network-management.connectivity-tests.update) argument --clear-source-datastream-private-connection: At most one of --clear-source-datastream-private-connection | --source-datastream-private-connection can be specified."},
	} {
		inv, _, _ := newTestInvocation(t, nil, "")
		root := newRootCmd(inv)
		root.SilenceErrors, root.SilenceUsage = true, true
		root.SetArgs(append([]string{"network-management", "connectivity-tests"}, append(tc.args, "--project", "p")...))
		c, err := root.ExecuteContextC(t.Context())
		if err == nil {
			t.Fatalf("%v: want error", tc.args)
		}
		if got := formatCLIError(c, err, "", false); !strings.HasPrefix(got, tc.want) || strings.Contains(got, "authenticated") {
			t.Errorf("error =\n%s\nwant\n%s", got, tc.want)
		}
	}
}

func TestNMConnectivityTestCloudRunRevisionValidation(t *testing.T) {
	newInv := newFakeAPIFactory(t, http.NotFoundHandler())
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"create", "t1", "--destination-cloud-run-revision", "bad"},
			"Invalid value for flag destination_cloud_run_revision: bad\nExpected Cloud Run revision in the following format:\n" +
				"  projects/my-project/locations/location/revisions/my-revision"},
		{[]string{"update", "t1", "--destination-cloud-run-revision", "projects/p/locations/l/revisions/r", "--clear-destination-cloud-run-revision"},
			"argument --clear-destination-cloud-run-revision: At most one of --clear-destination-cloud-run-revision | --destination-cloud-run-revision can be specified."},
	} {
		inv, _, _ := newInv()
		args := append([]string{"network-management", "connectivity-tests"}, tc.args...)
		err := runInvocation(inv, append(args, "--project", "p")...)
		if err == nil || err.Error() != tc.want {
			t.Errorf("%v: err = %v, want %q", tc.args, err, tc.want)
		}
	}
}
