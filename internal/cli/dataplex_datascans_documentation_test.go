package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/oauth2"
	dataplex "google.golang.org/api/dataplex/v1"
)

// dataplexCreateFake records the body of a dataScans create request.
func dataplexCreateFake(gotReq *string, gotBody *map[string]any) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*gotReq = r.Method + " " + r.URL.Path + "?" + r.URL.RawQuery
		_ = json.NewDecoder(r.Body).Decode(gotBody)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"name": "projects/p/locations/l/operations/op1"})
	})
}

// TestDataplexDatascansCreateSQLDialect checks --sql-dialect on
// data-documentation scans (gcloud-python 592.0.0, #2156).
func TestDataplexDatascansCreateSQLDialect(t *testing.T) {
	var gotReq string
	var gotBody map[string]any
	inv, stdout, _ := newFakeAPIInvocation(t, dataplexCreateFake(&gotReq, &gotBody))
	err := runInvocation(inv, "dataplex", "datascans", "create", "s1", "--project=p", "--location=l",
		"--data-source=//bigquery.googleapis.com/projects/p/datasets/d/tables/t", "--type=data-documentation",
		"--sql-dialect=SPARK_SQL")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(gotReq, "POST /v1/projects/p/locations/l/dataScans?") || !strings.Contains(gotReq, "dataScanId=s1") {
		t.Errorf("request = %q", gotReq)
	}
	spec, _ := gotBody["dataDocumentationSpec"].(map[string]any)
	if spec["sqlDialect"] != "SPARK_SQL" {
		t.Errorf("body = %v", gotBody)
	}
	if !strings.Contains(stdout.String(), "operations/op1") {
		t.Errorf("stdout = %q", stdout.String())
	}
}

func TestDataplexDatascansCreateDocumentationFlagErrors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--type=data-documentation", "--sql-dialect=MYSQL"},
			"argument --sql-dialect: Invalid choice: 'MYSQL'. Valid choices are [GOOGLE_SQL, SPARK_SQL]."},
		{[]string{"--type=data-profile", "--custom-instructions=x"},
			"--custom-instructions can only be used with --type=data-documentation"},
		{[]string{"--sql-dialect=GOOGLE_SQL"}, "--sql-dialect can only be used with --type=data-documentation"},
	} {
		var gotReq string
		var gotBody map[string]any
		inv, _, _ := newFakeAPIInvocation(t, dataplexCreateFake(&gotReq, &gotBody))
		args := append([]string{"dataplex", "datascans", "create", "s1", "--project=p", "--location=l", "--data-source=x"}, tc.args...)
		if err := runInvocation(inv, args...); err == nil || err.Error() != tc.want {
			t.Errorf("%v: err = %v, want %q", tc.args, err, tc.want)
		}
		if gotReq != "" {
			t.Errorf("%v: unexpected request %q", tc.args, gotReq)
		}
	}
}

// TestDataplexCreateScanREST checks --custom-instructions is sent over REST
// alongside the rest of the scan (#2156).
func TestDataplexCreateScanREST(t *testing.T) {
	var gotReq string
	var gotBody map[string]any
	server := httptest.NewServer(dataplexCreateFake(&gotReq, &gotBody))
	defer server.Close()
	defer SetRestTokenSourceForTest(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "t"}))()
	defer SetRestUserProjectForTest("qp")()

	grp := newDataplexCmds(legacyTestInvocation())
	scan := &dataplex.GoogleCloudDataplexV1DataScan{
		Data:                  &dataplex.GoogleCloudDataplexV1DataSource{Entity: "e"},
		DataDocumentationSpec: &dataplex.GoogleCloudDataplexV1DataDocumentationSpec{SqlDialect: "GOOGLE_SQL"},
	}
	op, err := grp.dataplexCreateScanREST(context.Background(), newRESTClient(server.URL+"/v1"), "projects/p/locations/l", "s1", scan, "Describe columns tersely.")
	if err != nil {
		t.Fatal(err)
	}
	if op != "projects/p/locations/l/operations/op1" || gotReq != "POST /v1/projects/p/locations/l/dataScans?dataScanId=s1" {
		t.Errorf("op = %q, request = %q", op, gotReq)
	}
	spec, _ := gotBody["dataDocumentationSpec"].(map[string]any)
	data, _ := gotBody["data"].(map[string]any)
	if spec["customInstructions"] != "Describe columns tersely." || spec["sqlDialect"] != "GOOGLE_SQL" || data["entity"] != "e" {
		t.Errorf("body = %v", gotBody)
	}
}
