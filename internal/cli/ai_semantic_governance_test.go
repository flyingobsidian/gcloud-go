package cli

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	aiplatform "google.golang.org/api/aiplatform/v1"
)

func TestAISGPDenialMessageFlag(t *testing.T) {
	grp := newAiCmds(legacyTestInvocation())
	for _, c := range []string{"create", "update"} {
		cmd, _, err := grp.aiSGPCmd.Find([]string{c})
		if err != nil || cmd.Name() != c {
			t.Fatalf("semantic-governance-policies %s missing", c)
		}
		if cmd.Flags().Lookup("agent-response-denial-message") == nil {
			t.Errorf("%s: missing --agent-response-denial-message", c)
		}
	}
}

func TestAISGPSetDenialMessage(t *testing.T) {
	body := &aiplatform.GoogleCloudAiplatformV1SemanticGovernancePolicy{DisplayName: "p"}
	aiSGPSetDenialMessage(body, "Not allowed")
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"agentResponseCustomization":{"denialMessage":"Not allowed"},"displayName":"p"}`
	if string(raw) != want {
		t.Errorf("got %s, want %s", raw, want)
	}

	// An explicitly empty message is still sent.
	empty := &aiplatform.GoogleCloudAiplatformV1SemanticGovernancePolicy{}
	aiSGPSetDenialMessage(empty, "")
	raw, _ = json.Marshal(empty)
	if string(raw) != `{"agentResponseCustomization":{"denialMessage":""}}` {
		t.Errorf("empty message: got %s", raw)
	}
}

func TestAISGPUpdateMaskFor(t *testing.T) {
	tests := []struct {
		name      string
		body      *aiplatform.GoogleCloudAiplatformV1SemanticGovernancePolicy
		denialSet bool
		want      string
	}{
		{"denial only", &aiplatform.GoogleCloudAiplatformV1SemanticGovernancePolicy{}, true,
			"agentResponseCustomization.denialMessage"},
		{"config only", &aiplatform.GoogleCloudAiplatformV1SemanticGovernancePolicy{
			NaturalLanguageConstraint: "c", Description: "d"}, false,
			"description,naturalLanguageConstraint"},
		{"config and denial", &aiplatform.GoogleCloudAiplatformV1SemanticGovernancePolicy{
			Description: "d"}, true,
			"agentResponseCustomization.denialMessage,description"},
		{"config sets customization", &aiplatform.GoogleCloudAiplatformV1SemanticGovernancePolicy{
			AgentResponseCustomization: &aiplatform.GoogleCloudAiplatformV1AgentResponseCustomization{DenialMessage: "x"}}, true,
			"agentResponseCustomization"},
	}
	for _, tt := range tests {
		if got := aiSGPUpdateMaskFor(tt.body, tt.denialSet); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

// aiSGPFakeAPI answers every create or patch with op and records the
// request URLs.
type aiSGPFakeAPI struct {
	op   string
	urls []string
}

func (a *aiSGPFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.urls = append(a.urls, r.Method+" "+r.URL.String())
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, a.op)
}

const aiSGPConflictOp = `{
  "name": "projects/p/locations/us-central1/semanticGovernancePolicies/pol/operations/1",
  "done": true,
  "metadata": {"policyAnalysis": {"state": "SUCCEEDED", "findings": [
    {"type": "CONFLICT", "reason": "Both apply", "explanation": "One allows, one denies",
     "involvedPolicies": [
       {"semanticGovernancePolicy": "projects/p/locations/us-central1/semanticGovernancePolicies/pol"},
       {"semanticGovernancePolicy": "projects/p/locations/us-central1/semanticGovernancePolicies/other"},
       {"semanticGovernancePolicy": "projects/p/locations/us-central1/semanticGovernancePolicies/dry", "dryRun": true}]},
    {"type": "REDUNDANCY",
     "involvedPolicies": [{"semanticGovernancePolicy": "projects/p/locations/us-central1/semanticGovernancePolicies/third"}]}]}},
  "error": {"code": 9, "message": "conflicts", "details": [
    {"@type": "type.googleapis.com/google.rpc.ErrorInfo", "reason": "SEMANTIC_GOVERNANCE_POLICY_CONFLICTS_FOUND"}]}
}`

func aiSGPConfigFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p.yaml")
	if err := os.WriteFile(path, []byte("description: d\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestAISGPCreateConflicts(t *testing.T) {
	api := &aiSGPFakeAPI{op: aiSGPConflictOp}
	inv, stdout, _ := newFakeAPIInvocation(t, api)
	err := runInvocation(inv, "ai", "semantic-governance-policies", "create", "--region", "us-central1",
		"--project", "p", "--policy-id", "pol", "--config-file", aiSGPConfigFile(t))
	want := "Policy [pol] wasn't saved: it conflicts with other policies on its agent.\n" +
		"  CONFLICT with [other, dry (dry run)]\n" +
		"    Reason: Both apply\n" +
		"    Explanation: One allows, one denies\n" +
		"Other findings, which don't block the save:\n" +
		"  REDUNDANCY with [third]\n" +
		"To save it anyway, run the command again with --ignore-conflicts."
	var vErr *verbatimError
	if !errors.As(err, &vErr) || err.Error() != want {
		t.Errorf("err = %v, want verbatim\n%s", err, want)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
	if len(api.urls) != 1 || strings.Contains(api.urls[0], "ignoreConflicts") {
		t.Errorf("urls = %v, want one create without ignoreConflicts", api.urls)
	}
}

func TestAISGPIgnoreConflicts(t *testing.T) {
	for _, args := range [][]string{
		{"create", "--policy-id", "pol"},
		{"update", "pol"},
	} {
		api := &aiSGPFakeAPI{op: `{"name": "projects/p/locations/us-central1/operations/1", "done": true,
			"metadata": {"policyAnalysis": {"state": "SKIPPED"}}}`}
		inv, _, stderr := newFakeAPIInvocation(t, api)
		full := append([]string{"ai", "semantic-governance-policies"}, args...)
		full = append(full, "--region", "us-central1", "--project", "p", "--config-file", aiSGPConfigFile(t), "--ignore-conflicts")
		if err := runInvocation(inv, full...); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if len(api.urls) != 1 || !strings.Contains(api.urls[0], "ignoreConflicts=true") {
			t.Errorf("%v: urls = %v, want ignoreConflicts=true", args, api.urls)
		}
		if strings.Contains(stderr.String(), "WARNING") {
			t.Errorf("%v: stderr = %q, want no warning", args, stderr)
		}
	}
}

func TestAISGPUpdateFindingWarnings(t *testing.T) {
	api := &aiSGPFakeAPI{op: `{"name": "projects/p/locations/us-central1/operations/1", "done": true,
		"metadata": {"policyAnalysis": {"state": "FAILED", "error": {"message": "backend unavailable"}, "findings": [
		  {"type": "REDUNDANCY", "involvedPolicies": [{"semanticGovernancePolicy": "x/semanticGovernancePolicies/third"}]}]}}}`}
	inv, _, stderr := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "ai", "semantic-governance-policies", "update", "pol", "--region", "us-central1",
		"--project", "p", "--config-file", aiSGPConfigFile(t)); err != nil {
		t.Fatal(err)
	}
	want := "WARNING: Policy [pol] was saved with these findings from the conflict check:\n" +
		"  REDUNDANCY with [third]\n" +
		"WARNING: Policy [pol] was saved without a conflict check: backend unavailable\n"
	if !strings.HasPrefix(stderr.String(), want) {
		t.Errorf("stderr = %q, want prefix %q", stderr, want)
	}
}

func TestAISGPOtherOperationErrorNotReported(t *testing.T) {
	api := &aiSGPFakeAPI{op: `{"name": "projects/p/locations/us-central1/operations/1", "done": true,
		"error": {"code": 3, "message": "bad"}}`}
	inv, _, _ := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "ai", "semantic-governance-policies", "create", "--region", "us-central1",
		"--project", "p", "--policy-id", "pol", "--config-file", aiSGPConfigFile(t)); err != nil {
		t.Errorf("err = %v, want none", err)
	}
}
