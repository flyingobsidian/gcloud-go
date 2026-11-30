package cli

import (
	"fmt"
	"net/http"
	"testing"
)

// Since gcloud-python 593.0.0 the GA authorization IAM commands call the
// agentidentity v1 API (previously v1alpha on alpha/beta only).
func TestAgentIdentityAuthorizationsGetIamPolicyUsesV1(t *testing.T) {
	var got string
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Method + " " + r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"etag":"BwY="}`)
	})
	inv, stdout, _ := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "agent-identity", "auth-providers", "authorizations", "get-iam-policy",
		"my-auth", "--auth-provider=ap", "--location=us-central1", "--project=p", "--format=json"); err != nil {
		t.Fatal(err)
	}
	want := "GET /v1/projects/p/locations/us-central1/authProviders/ap/authorizations/my-auth:getIamPolicy"
	if got != want {
		t.Errorf("request = %q, want %q", got, want)
	}
	if stdout.Len() == 0 {
		t.Error("no output")
	}
}
