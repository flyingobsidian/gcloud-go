package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"google.golang.org/api/googleapi"
	redis "google.golang.org/api/redis/v1"
)

// The expected outputs in this file are gcloud-python 596.0.1's
// (/usr/bin/gcloud): its HttpException and FormatStatusDetails for the same
// inputs, or its output for the same command against the same fake API
// (api_endpoint_overrides).

// serviceDisabledBody is a real SERVICE_DISABLED error response.
const serviceDisabledBody = `{
  "error": {
    "code": 403,
    "message": "Cloud Memorystore for Memcached API has not been used in project p before or it is disabled. Enable it by visiting https://console.developers.google.com/apis/api/memcache.googleapis.com/overview?project=p then retry. If you enabled this API recently, wait a few minutes for the action to propagate to our systems and retry.",
    "status": "PERMISSION_DENIED",
    "details": [
      {
        "@type": "type.googleapis.com/google.rpc.ErrorInfo",
        "reason": "SERVICE_DISABLED",
        "domain": "googleapis.com",
        "metadata": {
          "serviceTitle": "Cloud Memorystore for Memcached API",
          "consumer": "projects/p",
          "service": "memcache.googleapis.com",
          "activationUrl": "https://console.developers.google.com/apis/api/memcache.googleapis.com/overview?project=p",
          "containerInfo": "p"
        }
      },
      {
        "@type": "type.googleapis.com/google.rpc.LocalizedMessage",
        "locale": "en-US",
        "message": "Cloud Memorystore for Memcached API has not been used in project p before or it is disabled. Enable it by visiting https://console.developers.google.com/apis/api/memcache.googleapis.com/overview?project=p then retry. If you enabled this API recently, wait a few minutes for the action to propagate to our systems and retry."
      },
      {
        "@type": "type.googleapis.com/google.rpc.Help",
        "links": [
          {
            "description": "Google developers console API activation",
            "url": "https://console.developers.google.com/apis/api/memcache.googleapis.com/overview?project=p"
          }
        ]
      }
    ]
  }
}`

func TestFormatCLIErrorHTTPDetails(t *testing.T) {
	apiErr := &googleapi.Error{Code: 403, Body: serviceDisabledBody}
	var body struct {
		Error struct{ Message string } `json:"error"`
	}
	if err := json.Unmarshal([]byte(serviceDisabledBody), &body); err != nil {
		t.Fatal(err)
	}
	apiErr.Message = body.Error.Message
	msg := body.Error.Message

	parsed := "ERROR: (gcloud) PERMISSION_DENIED: " + msg + "\n" +
		msg + "\n" +
		"Google developers console API activation\n" +
		"https://console.developers.google.com/apis/api/memcache.googleapis.com/overview?project=p\n" +
		"- '@type': type.googleapis.com/google.rpc.ErrorInfo\n" +
		"  domain: googleapis.com\n" +
		"  metadata:\n" +
		"    activationUrl: https://console.developers.google.com/apis/api/memcache.googleapis.com/overview?project=p\n" +
		"    consumer: projects/p\n" +
		"    containerInfo: p\n" +
		"    service: memcache.googleapis.com\n" +
		"    serviceTitle: Cloud Memorystore for Memcached API\n" +
		"  reason: SERVICE_DISABLED"
	if got := formatCLIError(nil, apiErr, "", true); got != parsed {
		t.Errorf("parse_error_details=true:\n%s\nwant:\n%s", got, parsed)
	}

	unparsed := "ERROR: (gcloud) PERMISSION_DENIED: " + msg + "\n" +
		"- '@type': type.googleapis.com/google.rpc.ErrorInfo\n" +
		"  domain: googleapis.com\n" +
		"  metadata:\n" +
		"    activationUrl: https://console.developers.google.com/apis/api/memcache.googleapis.com/overview?project=p\n" +
		"    consumer: projects/p\n" +
		"    containerInfo: p\n" +
		"    service: memcache.googleapis.com\n" +
		"    serviceTitle: Cloud Memorystore for Memcached API\n" +
		"  reason: SERVICE_DISABLED\n" +
		"- '@type': type.googleapis.com/google.rpc.LocalizedMessage\n" +
		"  locale: en-US\n" +
		"  message: Cloud Memorystore for Memcached API has not been used in project p before\n" +
		"    or it is disabled. Enable it by visiting https://console.developers.google.com/apis/api/memcache.googleapis.com/overview?project=p\n" +
		"    then retry. If you enabled this API recently, wait a few minutes for the action\n" +
		"    to propagate to our systems and retry.\n" +
		"- '@type': type.googleapis.com/google.rpc.Help\n" +
		"  links:\n" +
		"  - description: Google developers console API activation\n" +
		"    url: https://console.developers.google.com/apis/api/memcache.googleapis.com/overview?project=p"
	if got := formatCLIError(nil, apiErr, "", false); got != unparsed {
		t.Errorf("parse_error_details=false:\n%s\nwant:\n%s", got, unparsed)
	}
}

// TestFormatCLIErrorHTTPNoDetails checks that a body that isn't a JSON
// error, or has no details, adds nothing to the message.
func TestFormatCLIErrorHTTPNoDetails(t *testing.T) {
	for _, body := range []string{"", "not json", `{"error":{"code":404,"message":"x"}}`, `{"error":{"details":[]}}`, `[1]`} {
		apiErr := &googleapi.Error{Code: 404, Message: "Not found", Body: body}
		if got, want := formatCLIError(nil, apiErr, "", true), "ERROR: (gcloud) NOT_FOUND: Not found."; got != want {
			t.Errorf("body %q: got %q, want %q", body, got, want)
		}
	}
}

// opErrorStatus is a failed operation's error with each kind of detail.
const opErrorStatus = `{
  "code": 9,
  "message": "Instance is in a state that does not allow deletion",
  "details": [
    {"@type": "type.googleapis.com/google.rpc.ErrorInfo", "reason": "INVALID_STATE", "domain": "redis.googleapis.com",
     "metadata": {"state": "CREATING", "instance": "projects/p/locations/us-central1/instances/foo"}},
    {"@type": "type.googleapis.com/google.rpc.LocalizedMessage", "locale": "en-US",
     "message": "Wait for the instance to finish\ncreating, then retry."},
    {"@type": "type.googleapis.com/google.rpc.Help",
     "links": [{"description": "Redis instance states", "url": "https://cloud.google.com/memorystore/docs/redis"}]},
    {"@type": "type.googleapis.com/google.rpc.PreconditionFailure",
     "violations": [{"type": "STATE", "subject": "instances/foo",
       "description": "The instance must be READY before it can be deleted; it is currently CREATING and will be ready soon."}]}
  ]
}`

// failedOpAPI answers every request with a pending operation, except an
// operation poll, which gets the operation done with opErrorStatus.
func failedOpAPI(t *testing.T) http.Handler {
	t.Helper()
	var status map[string]any
	if err := json.Unmarshal([]byte(opErrorStatus), &status); err != nil {
		t.Fatal(err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		op := map[string]any{"name": "projects/p/locations/us-central1/operations/op-123"}
		if r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/operations/") {
			op["done"] = true
			op["error"] = status
		}
		_ = json.NewEncoder(w).Encode(op)
	})
}

// runFormatted runs args against api and returns the ERROR line gcloud-go
// prints for the command's error.
func runFormatted(t *testing.T, api http.Handler, env map[string]string, args ...string) string {
	t.Helper()
	inv, _, _ := newFakeAPIFactoryEnv(t, api, env)()
	root := newRootCmd(inv)
	root.SetArgs(args)
	inv.ctx = context.Background()
	executed, err := root.ExecuteContextC(inv.ctx)
	if err == nil {
		t.Fatalf("%v: no error", args)
	}
	return inv.formatError(executed, err)
}

const opErrorDetailsParsed = "Wait for the instance to finish\n" +
	"creating, then retry.\n" +
	"Redis instance states\n" +
	"https://cloud.google.com/memorystore/docs/redis\n" +
	"- '@type': type.googleapis.com/google.rpc.ErrorInfo\n" +
	"  domain: redis.googleapis.com\n" +
	"  metadata:\n" +
	"    instance: projects/p/locations/us-central1/instances/foo\n" +
	"    state: CREATING\n" +
	"  reason: INVALID_STATE\n" +
	"- '@type': type.googleapis.com/google.rpc.PreconditionFailure\n" +
	"  violations:\n" +
	"  - description: The instance must be READY before it can be deleted; it is currently\n" +
	"      CREATING and will be ready soon.\n" +
	"    subject: instances/foo\n" +
	"    type: STATE"

const opErrorDetailsUnparsed = "- '@type': type.googleapis.com/google.rpc.ErrorInfo\n" +
	"  domain: redis.googleapis.com\n" +
	"  metadata:\n" +
	"    instance: projects/p/locations/us-central1/instances/foo\n" +
	"    state: CREATING\n" +
	"  reason: INVALID_STATE\n" +
	"- '@type': type.googleapis.com/google.rpc.LocalizedMessage\n" +
	"  locale: en-US\n" +
	"  message: |-\n" +
	"    Wait for the instance to finish\n" +
	"    creating, then retry.\n" +
	"- '@type': type.googleapis.com/google.rpc.Help\n" +
	"  links:\n" +
	"  - description: Redis instance states\n" +
	"    url: https://cloud.google.com/memorystore/docs/redis\n" +
	"- '@type': type.googleapis.com/google.rpc.PreconditionFailure\n" +
	"  violations:\n" +
	"  - description: The instance must be READY before it can be deleted; it is currently\n" +
	"      CREATING and will be ready soon.\n" +
	"    subject: instances/foo\n" +
	"    type: STATE"

// TestOperationErrorDetails checks a failed operation in a command that
// gcloud-python implements in Python (waiter.CloudOperationPoller): the
// operation's error message, then its details.
func TestOperationErrorDetails(t *testing.T) {
	args := []string{"alloydb", "clusters", "delete", "foo", "--region=us-central1", "--project=p", "--quiet"}
	head := "ERROR: (gcloud.alloydb.clusters.delete) Instance is in a state that does not allow deletion\n"
	if got, want := runFormatted(t, failedOpAPI(t), nil, args...), head+opErrorDetailsParsed; got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	env := map[string]string{"CLOUDSDK_CORE_PARSE_ERROR_DETAILS": "false"}
	if got, want := runFormatted(t, failedOpAPI(t), env, args...), head+opErrorDetailsUnparsed; got != want {
		t.Errorf("parse_error_details=false got:\n%s\nwant:\n%s", got, want)
	}
}

// TestOperationErrorDeclarative checks a failed operation in a command that
// gcloud-python declares in YAML (AsyncOperationPoller): the error Status as
// JSON, without details.
func TestOperationErrorDeclarative(t *testing.T) {
	got := runFormatted(t, failedOpAPI(t), nil, "redis", "instances", "delete", "foo", "--region=us-central1", "--project=p", "--quiet")
	want := `ERROR: (gcloud.redis.instances.delete) {
  "code": 9,
  "details": [
    {
      "@type": "type.googleapis.com/google.rpc.ErrorInfo",
      "domain": "redis.googleapis.com",
      "metadata": {
        "instance": "projects/p/locations/us-central1/instances/foo",
        "state": "CREATING"
      },
      "reason": "INVALID_STATE"
    },
    {
      "@type": "type.googleapis.com/google.rpc.LocalizedMessage",
      "locale": "en-US",
      "message": "Wait for the instance to finish\ncreating, then retry."
    },
    {
      "@type": "type.googleapis.com/google.rpc.Help",
      "links": [
        {
          "description": "Redis instance states",
          "url": "https://cloud.google.com/memorystore/docs/redis"
        }
      ]
    },
    {
      "@type": "type.googleapis.com/google.rpc.PreconditionFailure",
      "violations": [
        {
          "description": "The instance must be READY before it can be deleted; it is currently CREATING and will be ready soon.",
          "subject": "instances/foo",
          "type": "STATE"
        }
      ]
    }
  ],
  "message": "Instance is in a state that does not allow deletion"
}`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestNewOperationErrorFromClientStatus checks newOperationError with a
// generated client's Status, whose details are raw JSON.
func TestNewOperationErrorFromClientStatus(t *testing.T) {
	st := &redis.Status{Code: 9, Message: "boom", Details: []googleapi.RawMessage{
		googleapi.RawMessage(`{"@type":"type.googleapis.com/google.rpc.DebugInfo","detail":"d","n":12345678901234567890,"f":1.0}`),
	}}
	e := newOperationError(st)
	if e.Error() != "boom" {
		t.Errorf("Error() = %q", e.Error())
	}
	// apitools decodes an int beyond int64 as a float.
	want := "- '@type': type.googleapis.com/google.rpc.DebugInfo\n  detail: d\n  f: 1.0\n  n: 1.23457e+19"
	if got := formatStatusDetails(e.status, true); got != want {
		t.Errorf("details:\n%s\nwant:\n%s", got, want)
	}
	if got := newOperationError(&redis.Status{}).Error(); got != "Operation failed." {
		t.Errorf("empty message: %q", got)
	}
}

// TestFormatStatusDetailsEdgeCases covers HttpErrorPayload's handling of
// unusual details, each checked against gcloud-python.
func TestFormatStatusDetailsEdgeCases(t *testing.T) {
	const lm = "type.googleapis.com/google.rpc.LocalizedMessage"
	const help = "type.googleapis.com/google.rpc.Help"
	tests := []struct {
		name, details string
		parse         bool
		want          string
	}{
		{"no details", `[]`, true, ""},
		{"localized messages skip leading missing", `[{"@type":"` + lm + `"},{"@type":"` + lm + `","message":"z"},{"@type":"` + lm + `"}]`, true, "z"},
		{"localized messages keep later missing", `[{"@type":"` + lm + `","message":"a"},{"@type":"` + lm + `"},{"@type":"` + lm + `","message":"z"}]`, true, "a\nNone\nz"},
		{"localized message empty", `[{"@type":"` + lm + `","message":""}]`, true, ""},
		{"localized message scalar types", `[{"@type":"` + lm + `","message":"a"},{"@type":"` + lm + `","message":false},{"@type":"` + lm + `","message":1.5},{"@type":"` + lm + `","message":[1,"x"]}]`, true, "a\nFalse\n1.5\n[1, 'x']"},
		{"help links flatten values", `[{"@type":"` + help + `","links":[{"url":"u1","description":"d1"},{"z":"zz","a":{"n":1},"b":[1,2]}]},{"@type":"` + help + `"}]`, true, "d1\nu1\n1\n1\n2\nzz"},
		{"help links falsy values", `[{"@type":"` + help + `","links":[{"url":"u","d":0,"e":false,"f":null,"g":[],"h":1.0}]}]`, true, "1.0\nu"},
		{"detail without type stops unparsed", `[{"reason":"r"},{"@type":"` + lm + `","message":"x"}]`, true, "x"},
		{"type suffix", `[{"@type":"google.rpc.LocalizedMessage","message":"x"},{"@type":"a/b.LocalizedMessage","message":"y"}]`, true, "x\ny\n- '@type': a/b.LocalizedMessage\n  message: y"},
		{"non-object detail", `[{"@type":"` + lm + `","message":"x"},"s"]`, true, ""},
		{"non-object detail unparsed", `["s",{"a":1}]`, false, "- s\n- a: 1"},
		{"escapes expanded", `[{"@type":"t","x":"a~a~b ~C~ ~E~"}]`, true, "- '@type': t\n  x: ab : ~"},
		{"trailing nulls", `[{"@type":"t","l":[["x"],null],"m":[null],"n":null}]`, true, "- '@type': t\n  l:\n  - - x\n  m: null\n  n: null"},
		{"literal keep", `[{"@type":"t","x":"a\n\n"}]`, true, "- '@type': t\n  x: |+\n    a\n\n..."},
		{"literal indent", `[{"@type":"t","x":" lead\nx"}]`, true, "- '@type': t\n  x: |2-\n     lead\n    x"},
		{"complex key", `[{"@type":"t","m":{"a\nb":{"c":1}}}]`, true, "- '@type': t\n  m:\n    ? \"a\\nb\"\n    : c: 1"},
		{"quoting", `[{"@type":"t","a":"123","b":"it's: x","c":"x\ty","d":"","e":"- d","f":"a #b","g":"ü"}]`, true,
			"- '@type': t\n  a: '123'\n  b: \"it's: x\"\n  c: \"x\\ty\"\n  d: ''\n  e: '- d'\n  f: 'a #b'\n  g: ü"},
		{"floats", `[{"@type":"t","a":509541.2821201154,"b":100000.0,"c":1e-05,"d":9882583675629942.0,"e":12345.6}]`, true,
			"- '@type': t\n  a: 509541.3\n  b: 100000.0\n  c: 1e-05\n  d: 9.88258e+15\n  e: 12345.6"},
		{"fold single quoted", `[{"@type":"t","x":"Another long description: with a colon-space that needs quoting and is also very long indeed, more than eighty."}]`, true,
			"- '@type': t\n  x: 'Another long description: with a colon-space that needs quoting and is also\n    very long indeed, more than eighty.'"},
		{"fold double quoted", `[{"@type":"t","x":"it's a long string with a quote that needs double quoting and folding beyond eighty\u0001 columns ok"}]`, true,
			"- '@type': t\n  x: \"it's a long string with a quote that needs double quoting and folding beyond\\\n    \\ eighty\\x01 columns ok\""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, _ := decodePyJSON(`{"code":3,"message":"m","details":` + tt.details + `}`).(map[string]any)
			if status == nil {
				t.Fatal("bad test JSON")
			}
			if got := formatStatusDetails(status, tt.parse); got != tt.want {
				t.Errorf("got:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestPyFormatPrecision6(t *testing.T) {
	for f, want := range map[float64]string{
		12345.6: "12345.6", 99999.9: "99999.9", 100000: "1e+05", 123456: "1.23456e+05",
		509541.28: "5.09541e+05", 12345: "12345.0", 0.0001: "0.0001", 0.00001234: "1.234e-05",
		1e15: "1e+15", 5: "5.0", 0: "0.0", -2.5: "-2.5", 1234567: "1.23457e+06",
	} {
		if got := pyFormatPrecision6(f); got != want {
			t.Errorf("pyFormatPrecision6(%v) = %q, want %q", f, got, want)
		}
	}
}

func TestIsDeclarativeAsyncCommand(t *testing.T) {
	inv, _, _ := newTestInvocation(t, nil, "")
	root := newRootCmd(inv)
	for args, want := range map[string]bool{
		"redis instances delete":    true,
		"memcache instances create": true,
		"alloydb clusters delete":   false,
		"alloydb clusters create":   false,
	} {
		cmd, _, err := root.Find(strings.Fields(args))
		if err != nil {
			t.Fatalf("%s: %v", args, err)
		}
		if got := isDeclarativeAsyncCommand(cmd); got != want {
			t.Errorf("isDeclarativeAsyncCommand(%s) = %v, want %v", args, got, want)
		}
	}
}

// TestDeclarativeAsyncCommands checks declarative_async_commands.txt against
// the gcloud-python surface in $GCLOUD_PYTHON_SURFACE (the SDK's
// lib/surface), and rewrites it when $UPDATE_DECLARATIVE_COMMANDS is set.
func TestDeclarativeAsyncCommands(t *testing.T) {
	surface := os.Getenv("GCLOUD_PYTHON_SURFACE")
	if surface == "" {
		t.Skip("GCLOUD_PYTHON_SURFACE not set")
	}
	request := regexp.MustCompile(`(?m)^\s*request:`)
	async := regexp.MustCompile(`(?m)^\s*async:`)
	partials := regexp.MustCompile(`(?m)^_PARTIALS_:\s*true`)
	declarative := func(data []byte) bool {
		s := string(data)
		return !strings.Contains(s, "is_python_command: true") && request.MatchString(s) && async.MatchString(s)
	}
	var paths []string
	err := filepath.WalkDir(surface, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if strings.HasPrefix(name, "_") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".yaml") || strings.HasPrefix(name, "_") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		base := strings.TrimSuffix(name, ".yaml")
		ok := declarative(data)
		if partials.Match(data) {
			ok = false
			matches, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "_partials", "_"+base+"_*.yaml"))
			for _, m := range matches {
				track := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(m), "_"+base+"_"), ".yaml")
				if strings.ContainsAny(track, "_.") {
					continue // another command's partial
				}
				if pd, err := os.ReadFile(m); err == nil && declarative(pd) {
					ok = true
				}
			}
		}
		if ok {
			rel, _ := filepath.Rel(surface, filepath.Join(filepath.Dir(path), base))
			paths = append(paths, strings.ReplaceAll(strings.ReplaceAll(rel, string(filepath.Separator), " "), "_", "-"))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(paths)
	want := strings.Join(paths, "\n") + "\n"
	if os.Getenv("UPDATE_DECLARATIVE_COMMANDS") != "" {
		if err := os.WriteFile("declarative_async_commands.txt", []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if declarativeAsyncCommandsText != want {
		t.Errorf("declarative_async_commands.txt is out of date; rerun with UPDATE_DECLARATIVE_COMMANDS=1")
	}
}
