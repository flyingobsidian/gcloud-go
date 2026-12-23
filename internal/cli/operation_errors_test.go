package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/api/googleapi"
)

// The expected outputs in this file are gcloud-python 596.0.1's
// (/usr/bin/gcloud) for the same commands against a fake API that returns
// the same operations (api_endpoint_overrides), with the project renamed.
// Where gcloud-go's command differs from gcloud-python's (release track,
// command path), only the operation error part is compared.

const testOpName = "projects/p/locations/us-central1/operations/op-123"

// opDetailsStatus is a failed operation's error with details.
const opDetailsStatus = `{"code": 9, "message": "Instance is in a state that does not allow deletion",
 "details": [
  {"@type": "type.googleapis.com/google.rpc.ErrorInfo", "reason": "INVALID_STATE", "domain": "x.googleapis.com", "metadata": {"state": "CREATING"}},
  {"@type": "type.googleapis.com/google.rpc.LocalizedMessage", "locale": "en-US", "message": "Wait for it, then retry."},
  {"@type": "type.googleapis.com/google.rpc.DebugInfo", "detail": "some detail", "details": "dd"}]}`

// opNoDotStatus is a failed operation's error whose message has no final
// period.
const opNoDotStatus = `{"code": 9, "message": "no dot here"}`

// opRichStatus is a failed operation's error with long strings, quotes,
// non-ASCII text and every JSON type in its details.
const opRichStatus = `{"code": 9, "message": "The connection profile could not be tested because the source database is unreachable from the region; check the network configuration and firewall rules.",
 "details": [
  {"@type": "type.googleapis.com/google.rpc.ErrorInfo", "reason": "INVALID_STATE", "domain": "datamigration.googleapis.com", "metadata": {"state": "CREATING", "long": "aaaa bbbb cccc dddd eeee ffff gggg hhhh iiii jjjj kkkk llll mmmm nnnn oooo pppp qqqq rrrr ssss tttt uuuu\nsecond line é 'q' \"dq\""}},
  {"@type": "type.googleapis.com/google.rpc.DebugInfo", "detail": "x", "n": 12345678901234567890, "f": 1.0, "b": true, "z": null, "l": [1, 2.5, "s", [], {}], "emptys": ""}]}`

// opFailAPI answers every request with the pending operation opName, except
// an operation poll, which gets the operation done with the error status
// (JSON, sent with its key order) from the pendingPolls+1'th poll on.
func opFailAPI(t *testing.T, opName, status string, pendingPolls int32) http.Handler {
	t.Helper()
	if !json.Valid([]byte(status)) {
		t.Fatalf("invalid status JSON: %s", status)
	}
	st := json.RawMessage(status)
	var polls atomic.Int32
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		op := map[string]any{"name": opName}
		if r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/operations/") && polls.Add(1) > pendingPolls {
			op["done"] = true
			op["error"] = st
		}
		_ = json.NewEncoder(w).Encode(op)
	})
}

// runOpCommand runs args against api and returns what gcloud-go writes to
// stderr and the ERROR line it prints for the command's error ("" if the
// command succeeds).
func runOpCommand(t *testing.T, api http.Handler, args ...string) (stderr, errLine string) {
	t.Helper()
	inv, _, errBuf := newFakeAPIFactoryEnv(t, api, nil)()
	root := newRootCmd(inv)
	root.SetArgs(args)
	inv.ctx = context.Background()
	executed, err := root.ExecuteContextC(inv.ctx)
	if err != nil {
		errLine = inv.formatError(executed, err)
	}
	return errBuf.String(), errLine
}

func TestMetastoreQueryMetadataFailed(t *testing.T) {
	failed := "ERROR: Failed to update service [projects/p/locations/us-central1/services/svc]: " +
		"Operation [" + testOpName + "] failed: .\n"
	for _, tt := range []struct {
		name, status, want string
	}{
		{"details", opDetailsStatus, "Status Code: 9\n" +
			"Error message: Instance is in a state that does not allow deletion\n" + failed},
		{"error details", `{"code": 3, "message": "bad query", "details": [{"@type": "type.googleapis.com/google.rpc.DebugInfo", "details": {"reason": "Syntax error near 'selec'", "line": 1}}]}`,
			"Status Code: 3\nError message: bad query\nError details: Syntax error near 'selec'\n" + failed},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stderr, errLine := runOpCommand(t, opFailAPI(t, testOpName, tt.status, 0),
				"metastore", "services", "query-metadata", "svc", "--location=us-central1", "--query=select 1", "--project=p")
			if errLine != "" {
				t.Errorf("error %q, want none", errLine)
			}
			if stderr != tt.want {
				t.Errorf("stderr:\n%s\nwant:\n%s", stderr, tt.want)
			}
		})
	}
}

func TestMetastoreDeleteFailed(t *testing.T) {
	for _, tt := range []struct {
		kind, status, message string
	}{
		{"service", opDetailsStatus, "Instance is in a state that does not allow deletion."},
		{"federation", opNoDotStatus, "no dot here."},
	} {
		t.Run(tt.kind, func(t *testing.T) {
			stderr, errLine := runOpCommand(t, opFailAPI(t, testOpName, tt.status, 0),
				"metastore", tt.kind+"s", "delete", "r1", "--location=us-central1", "--project=p", "--quiet")
			wantLog := "ERROR: Failed to delete " + tt.kind + " [projects/p/locations/us-central1/" + tt.kind + "s/r1]: " +
				"Operation [" + testOpName + "] failed: " + tt.message + "\n"
			if !strings.Contains(stderr, wantLog) {
				t.Errorf("stderr:\n%s\nwant it to contain:\n%s", stderr, wantLog)
			}
			want := "ERROR: (gcloud.metastore." + tt.kind + "s.delete) Some requested deletions did not succeed."
			if errLine != want {
				t.Errorf("got %q, want %q", errLine, want)
			}
		})
	}
}

func TestMetastoreDeclarativeFailed(t *testing.T) {
	_, errLine := runOpCommand(t, opFailAPI(t, testOpName, opNoDotStatus, 0),
		"metastore", "operations", "wait", "op-123", "--location=us-central1", "--project=p")
	want := "ERROR: (gcloud.metastore.operations.wait) {\n  \"code\": 9,\n  \"message\": \"no dot here\"\n}"
	if errLine != want {
		t.Errorf("got:\n%s\nwant:\n%s", errLine, want)
	}
}

func TestComposerPowerFailed(t *testing.T) {
	for _, tt := range []struct {
		verb, gerund, status, message string
	}{
		{"hibernate", "hibernating", opNoDotStatus, "no dot here"},
		{"resume", "resuming", opDetailsStatus, "Instance is in a state that does not allow deletion"},
	} {
		t.Run(tt.verb, func(t *testing.T) {
			_, errLine := runOpCommand(t, opFailAPI(t, testOpName, tt.status, 0),
				"composer", "environments", tt.verb, "env1", "--location=us-central1", "--project=p")
			want := "ERROR: (gcloud.composer.environments." + tt.verb + ") Error " + tt.gerund +
				" environment [projects/p/locations/us-central1/environments/env1]: Operation [" + testOpName + "] failed: " + tt.message
			if errLine != want {
				t.Errorf("got:\n%s\nwant:\n%s", errLine, want)
			}
		})
	}
}

func TestAppOperationFailed(t *testing.T) {
	const appOp = "apps/p/operations/op-123"
	for _, tt := range []struct {
		name, status, want string
	}{
		{"details", opDetailsStatus, `Error Response: [9] Instance is in a state that does not allow deletion

Details: [
  [
    {
      "@type": "type.googleapis.com/google.rpc.ErrorInfo",
      "domain": "x.googleapis.com",
      "metadata": {
        "state": "CREATING"
      },
      "reason": "INVALID_STATE"
    },
    {
      "@type": "type.googleapis.com/google.rpc.LocalizedMessage",
      "locale": "en-US",
      "message": "Wait for it, then retry."
    },
    {
      "@type": "type.googleapis.com/google.rpc.DebugInfo",
      "detail": "some detail",
      "details": "dd"
    }
  ]
]
`},
		{"numbers and non-ASCII", `{"code": 3, "message": "m", "details": [{"@type": "t", "x": "é", "f": 1.5, "big": 12345678901234567890}]}`,
			`Error Response: [3] m

Details: [
  [
    {
      "@type": "t",
      "big": 1.2345678901234567e+19,
      "f": 1.5,
      "x": "é"
    }
  ]
]
`},
		{"no dot", opNoDotStatus, "Error Response: [9] no dot here"},
		{"no fields", `{"details": []}`, "Error Response: [UNKNOWN] "},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, errLine := runOpCommand(t, opFailAPI(t, appOp, tt.status, 0),
				"app", "domain-mappings", "delete", "example.com", "--project=p", "--quiet")
			want := "ERROR: (gcloud.app.domain-mappings.delete) " + tt.want
			if errLine != want {
				t.Errorf("got:\n%s\nwant:\n%s", errLine, want)
			}
		})
	}
}

func TestDatabaseMigrationOperationFailed(t *testing.T) {
	_, errLine := runOpCommand(t, opFailAPI(t, testOpName, opRichStatus, 0),
		"database-migration", "connection-profiles", "test", "cp1", "--region=us-central1", "--project=p")
	// The message is "\n" + pprint.pformat(...), so the first line ends
	// with the space after the command path.
	want := "ERROR: (gcloud.database-migration.connection-profiles.test) \n" + `{'code': 9,
 'details': [{'@type': 'type.googleapis.com/google.rpc.ErrorInfo',
              'domain': 'datamigration.googleapis.com',
              'metadata': {'long': 'aaaa bbbb cccc dddd eeee ffff gggg hhhh '
                                   'iiii jjjj kkkk llll mmmm nnnn oooo pppp '
                                   'qqqq rrrr ssss tttt uuuu\n'
                                   'second line é \'q\' "dq"',
                           'state': 'CREATING'},
              'reason': 'INVALID_STATE'},
             {'@type': 'type.googleapis.com/google.rpc.DebugInfo',
              'b': True,
              'detail': 'x',
              'emptys': '',
              'f': 1.0,
              'l': [1, 2.5, 's', [], {}],
              'n': 1.2345678901234567e+19,
              'z': None}],
 'message': 'The connection profile could not be tested because the source '
            'database is unreachable from the region; check the network '
            'configuration and firewall rules.'}`
	if errLine != want {
		t.Errorf("got:\n%s\nwant:\n%s", errLine, want)
	}
}

// TestDatabaseMigrationNoResourceFailed checks a wait that gcloud-python does
// with CloudOperationPollerNoResources: the shared operation error.
func TestDatabaseMigrationNoResourceFailed(t *testing.T) {
	_, errLine := runOpCommand(t, opFailAPI(t, testOpName, opNoDotStatus, 0),
		"database-migration", "private-connections", "delete", "pc1", "--region=us-central1", "--project=p", "--quiet")
	if want := "ERROR: (gcloud.database-migration.private-connections.delete) no dot here"; errLine != want {
		t.Errorf("got %q, want %q", errLine, want)
	}
}

// opDetailsStatusRepr is the apitools repr of opDetailsStatus's details.
const opDetailsStatusRepr = `[<DetailsValueListEntry
 additionalProperties: [<AdditionalProperty
 key: '@type'
 value: <JsonValue
 string_value: 'type.googleapis.com/google.rpc.ErrorInfo'>>, <AdditionalProperty
 key: 'reason'
 value: <JsonValue
 string_value: 'INVALID_STATE'>>, <AdditionalProperty
 key: 'domain'
 value: <JsonValue
 string_value: 'x.googleapis.com'>>, <AdditionalProperty
 key: 'metadata'
 value: <JsonValue
 object_value: <JsonObject
 properties: [<Property
 key: 'state'
 value: <JsonValue
 string_value: 'CREATING'>>]>>>]>, <DetailsValueListEntry
 additionalProperties: [<AdditionalProperty
 key: '@type'
 value: <JsonValue
 string_value: 'type.googleapis.com/google.rpc.LocalizedMessage'>>, <AdditionalProperty
 key: 'locale'
 value: <JsonValue
 string_value: 'en-US'>>, <AdditionalProperty
 key: 'message'
 value: <JsonValue
 string_value: 'Wait for it, then retry.'>>]>, <DetailsValueListEntry
 additionalProperties: [<AdditionalProperty
 key: '@type'
 value: <JsonValue
 string_value: 'type.googleapis.com/google.rpc.DebugInfo'>>, <AdditionalProperty
 key: 'detail'
 value: <JsonValue
 string_value: 'some detail'>>, <AdditionalProperty
 key: 'details'
 value: <JsonValue
 string_value: 'dd'>>]>]`

func TestSourceManagerOperationFailed(t *testing.T) {
	args := []string{"source-manager", "operations", "wait", "op-123", "--region=us-central1", "--project=p"}
	for _, tt := range []struct {
		name, status, wantLog, wantErr string
	}{
		{"details", opDetailsStatus,
			"<Status\n code: 9\n details: " + opDetailsStatusRepr + "\n message: 'Instance is in a state that does not allow deletion'>",
			"Instance is in a state that does not allow deletion"},
		{"no message", `{"details": []}`, "<Status\n details: []>", "<Status\n details: []>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stderr, errLine := runOpCommand(t, opFailAPI(t, testOpName, tt.status, 0), args...)
			if want := "ERROR: Operation failed: " + tt.wantLog + "\n"; stderr != want {
				t.Errorf("stderr:\n%s\nwant:\n%s", stderr, want)
			}
			if want := "ERROR: (gcloud.source-manager.operations.wait) " + tt.wantErr; errLine != want {
				t.Errorf("got:\n%s\nwant:\n%s", errLine, want)
			}
		})
	}
}

// TestSourceManagerOperationFailedAfterPolling checks an operation that fails
// after it is polled: gcloud-python waits for it with CloudOperationPoller.
func TestSourceManagerOperationFailedAfterPolling(t *testing.T) {
	if testing.Short() {
		t.Skip("polls every 2s")
	}
	stderr, errLine := runOpCommand(t, opFailAPI(t, testOpName, opNoDotStatus, 1),
		"source-manager", "operations", "wait", "op-123", "--region=us-central1", "--project=p")
	if stderr != "" {
		t.Errorf("stderr %q, want none", stderr)
	}
	if want := "ERROR: (gcloud.source-manager.operations.wait) no dot here"; errLine != want {
		t.Errorf("got %q, want %q", errLine, want)
	}
}

func TestApitoolsStatusReprTypes(t *testing.T) {
	var st struct {
		Code    int64
		Message string
		Details []googleapi.RawMessage
	}
	if err := json.Unmarshal([]byte(opRichStatus), &st); err != nil {
		t.Fatal(err)
	}
	got := apitoolsDetailsRepr(st.Details[1:])
	want := `[<DetailsValueListEntry
 additionalProperties: [<AdditionalProperty
 key: '@type'
 value: <JsonValue
 string_value: 'type.googleapis.com/google.rpc.DebugInfo'>>, <AdditionalProperty
 key: 'detail'
 value: <JsonValue
 string_value: 'x'>>, <AdditionalProperty
 key: 'n'
 value: <JsonValue
 double_value: 1.2345678901234567e+19>>, <AdditionalProperty
 key: 'f'
 value: <JsonValue
 double_value: 1.0>>, <AdditionalProperty
 key: 'b'
 value: <JsonValue
 boolean_value: True>>, <AdditionalProperty
 key: 'z'
 value: <JsonValue
 is_null: True>>, <AdditionalProperty
 key: 'l'
 value: <JsonValue
 array_value: <JsonArray
 entries: [<JsonValue
 integer_value: 1>, <JsonValue
 double_value: 2.5>, <JsonValue
 string_value: 's'>, <JsonValue
 array_value: <JsonArray
 entries: []>>, <JsonValue
 object_value: <JsonObject
 properties: []>>]>>>, <AdditionalProperty
 key: 'emptys'
 value: <JsonValue
 string_value: ''>>]>]`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestEnableAPIFailed checks the API-enable prompt when the enable operation
// fails: gcloud-python's services_util.PrintOperation error replaces the
// command's error.
func TestEnableAPIFailed(t *testing.T) {
	inv, _, stderr := newFakeAPIFactoryEnv(t, opFailAPI(t, "operations/acf.p2-123", opDetailsStatus, 0),
		map[string]string{"CLOUDSDK_CORE_PROJECT": "p"})()
	inv.interactive = true
	inv.stdin = strings.NewReader("y\n")
	apiErr := &googleapi.Error{Code: 403, Message: "Redis API has not been used in project p before or it is disabled. " +
		"Enable it by visiting https://console.developers.google.com/apis/api/redis.googleapis.com/overview?project=p then retry."}
	retry, err := inv.offerEnableAPI(context.Background(), apiErr)
	if retry || err == nil {
		t.Fatalf("offerEnableAPI = %v, %v; want false and an error", retry, err)
	}
	if want := "Enabling service [redis.googleapis.com] on project [p]...\n"; !strings.HasSuffix(stderr.String(), want) {
		t.Errorf("stderr:\n%s\nwant it to end with:\n%s", stderr, want)
	}
	got := formatCLIError(nil, err, "This command is authenticated as someone.", true)
	want := `ERROR: (gcloud) The operation "operations/acf.p2-123" resulted in a failure "Instance is in a state that does not allow deletion".` +
		"\nDetails: \"" + opDetailsStatusRepr + "\"."
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestWaitServiceUsageOperationTimeout(t *testing.T) {
	inv, _, _ := newFakeAPIFactoryEnv(t, opFailAPI(t, "operations/x", opNoDotStatus, 1<<30), nil)()
	svc, err := inv.clients().ServiceUsage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// An interval beyond the 30-minute limit gives up after the first poll.
	_, err = waitServiceUsageOperation(context.Background(), svc, "operations/x", time.Hour)
	want := "ERROR: (gcloud) Timed out while waiting for operation operations/x. Note that the operation is still pending."
	if got := formatCLIError(nil, err, "auth", true); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPyPformat(t *testing.T) {
	for _, tt := range []struct {
		name string
		v    any
		want string
	}{
		{"short", map[string]any{"b": json.Number("1"), "a": "x"}, "{'a': 'x', 'b': 1}"},
		{"empty string", map[string]any{"k": strings.Repeat("v", 90), "e": ""},
			"{'e': '',\n 'k': '" + strings.Repeat("v", 90) + "'}"},
		{"top-level string", strings.Repeat("word ", 20),
			"('word word word word word word word word word word word word word word word '\n 'word word word word word ')"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := pyPformat(tt.v); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}
