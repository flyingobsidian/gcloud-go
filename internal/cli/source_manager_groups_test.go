package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// smFake serves Secure Source Manager v1. Mutations return an operation
// that is already done (or, with pending, one that finishes on the first
// poll) whose response is the resource "created" (named by created, else the
// request path); GETs return {"name": path} unless listed in lists.
type smFake struct {
	mu       sync.Mutex
	pending  bool
	created  string
	target   string // the last mutation's resource, for operation polls
	lists    map[string]string
	requests []string
	bodies   []map[string]any
}

func (f *smFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	data, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(data, &body)
	f.requests = append(f.requests, r.Method+" "+r.URL.Path+"?"+r.URL.Query().Encode())
	f.bodies = append(f.bodies, body)
	w.Header().Set("Content-Type", "application/json")
	name := strings.TrimPrefix(r.URL.Path, "/v1/")
	switch {
	case r.Method == http.MethodGet && strings.Contains(name, "/operations/"):
		fmt.Fprintf(w, `{"name":%q,"done":true,"response":{"name":%q}}`, name, f.resultName(f.target))
	case r.Method == http.MethodGet && f.lists[name] != "":
		fmt.Fprint(w, f.lists[name])
	case r.Method == http.MethodGet:
		fmt.Fprintf(w, `{"name":%q,"title":"t"}`, name)
	default:
		result := f.resultName(name)
		f.target = name
		if f.pending {
			fmt.Fprint(w, `{"name":"projects/p/locations/us-central1/operations/op1"}`)
			return
		}
		fmt.Fprintf(w, `{"name":"projects/p/locations/us-central1/operations/op1","done":true,"response":{"name":%q}}`, result)
	}
}

func (f *smFake) resultName(path string) string {
	if f.created != "" {
		return f.created
	}
	return path
}

func runSM(t *testing.T, f *smFake, args ...string) (string, string, error) {
	t.Helper()
	inv, stdout, stderr := newFakeAPIInvocation(t, f)
	err := runInvocation(inv, append(append([]string{"source-manager"}, args...), "--project", "p")...)
	return stdout.String(), stderr.String(), err
}

const smRepo = "projects/p/locations/us-central1/repositories/r"

func TestSourceManagerGroupsRegistered(t *testing.T) {
	root := newSourceManagerCmds(legacyTestInvocation()).sourceManagerCmd
	for _, p := range [][]string{
		{"branch-rules", "create"}, {"branch-rules", "delete"}, {"branch-rules", "describe"}, {"branch-rules", "list"}, {"branch-rules", "update"},
		{"hooks", "create"}, {"hooks", "delete"}, {"hooks", "describe"}, {"hooks", "list"}, {"hooks", "update"},
		{"issues", "close"}, {"issues", "create"}, {"issues", "delete"}, {"issues", "describe"}, {"issues", "list"}, {"issues", "open"}, {"issues", "update"},
		{"issues", "comments", "create"}, {"issues", "comments", "delete"}, {"issues", "comments", "describe"}, {"issues", "comments", "list"}, {"issues", "comments", "update"},
		{"pull-requests", "close"}, {"pull-requests", "create"}, {"pull-requests", "describe"}, {"pull-requests", "list"}, {"pull-requests", "list-file-diffs"},
		{"pull-requests", "merge"}, {"pull-requests", "open"}, {"pull-requests", "update"},
		{"pull-requests", "comments", "batch-create"}, {"pull-requests", "comments", "create"}, {"pull-requests", "comments", "delete"},
		{"pull-requests", "comments", "describe"}, {"pull-requests", "comments", "list"}, {"pull-requests", "comments", "resolve"},
		{"pull-requests", "comments", "unresolve"}, {"pull-requests", "comments", "update"},
	} {
		if c, _, err := root.Find(p); err != nil || c.Name() != p[len(p)-1] {
			t.Errorf("source-manager %s not registered", strings.Join(p, " "))
		}
	}
}

func TestSourceManagerBranchRuleCreate(t *testing.T) {
	f := &smFake{}
	stdout, stderr, err := runSM(t, f, "branch-rules", "create", "br1", "--repository", "r", "--region", "us-central1",
		"--include-pattern", "main", "--require-pull-request", "--minimum-approvals-count", "2")
	if err != nil {
		t.Fatal(err)
	}
	if want := "POST /v1/" + smRepo + "/branchRules?branchRuleId=br1"; f.requests[0] != want {
		t.Errorf("requests = %v, want first %q", f.requests, want)
	}
	want := map[string]any{
		"includePattern": "main", "minimumApprovalsCount": float64(2), "requirePullRequest": true,
		"requireCommentsResolved": false, "requireCodeOwnerApproval": false, "requireLinearHistory": false,
		"allowStaleReviews": false, "disabled": false,
	}
	if !reflect.DeepEqual(f.bodies[0], want) {
		t.Errorf("body = %v\nwant   %v", f.bodies[0], want)
	}
	if want := "Created [" + smRepo + "/branchRules/br1].\n"; stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
	// The operation was already done: its response is printed.
	if !strings.Contains(stdout, "name: "+smRepo+"/branchRules") {
		t.Errorf("stdout = %q", stdout)
	}
}

func TestSourceManagerBranchRuleUpdate(t *testing.T) {
	f := &smFake{pending: true}
	_, stderr, err := runSM(t, f, "branch-rules", "update", smRepo+"/branchRules/br1", "--no-disabled", "--minimum-reviews-count", "1")
	if err != nil {
		t.Fatal(err)
	}
	if want := "PATCH /v1/" + smRepo + "/branchRules/br1?updateMask=minimumReviewsCount%2Cdisabled"; f.requests[0] != want {
		t.Errorf("requests = %v, want first %q", f.requests, want)
	}
	if got := f.bodies[0]; got["disabled"] != false || got["minimumReviewsCount"] != float64(1) || got["name"] != smRepo+"/branchRules/br1" {
		t.Errorf("body = %v", got)
	}
	wantErr := "Waiting for branch rule to be updated...done.\nUpdated [" + smRepo + "/branchRules/br1].\n"
	if stderr != wantErr {
		t.Errorf("stderr = %q, want %q", stderr, wantErr)
	}
	// After waiting, the resource is fetched again.
	if last := f.requests[len(f.requests)-1]; !strings.HasPrefix(last, "GET /v1/"+smRepo+"/branchRules/br1?") {
		t.Errorf("last request = %q", last)
	}

	_, _, err = runSM(t, &smFake{}, "branch-rules", "update", "br1", "--repository", "r", "--region", "us-central1")
	want := "One of [--include-pattern, --minimum-approvals-count, --minimum-reviews-count, --require-pull-request, " +
		"--require-comments-resolved, --require-code-owner-approval, --require-linear-history, --allow-stale-reviews, " +
		"--disabled] must be supplied: At least one argument is required.."
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestSourceManagerResourceErrors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"hooks", "describe", "h1", "--repository", "r"},
			"Error parsing [hook].\nThe [hook] resource is not properly specified.\nFailed to find attribute [region]. " +
				"The attribute can be set in the following ways:\n- provide the argument `HOOK` on the command line with a fully specified name\n" +
				"- provide the argument `--region` on the command line"},
		{[]string{"issues", "comments", "describe", "c1", "--repository", "r", "--region", "us-central1"},
			"Error parsing [issue_comment].\nThe [issue_comment] resource is not properly specified.\nFailed to find attribute [issue]. " +
				"The attribute can be set in the following ways:\n- provide the argument `ISSUE_COMMENT` on the command line with a fully specified name\n" +
				"- provide the argument `--issue` on the command line"},
		{[]string{"issues", "create", "--title", "x", "--region", "us-central1"}, "argument --repository: Must be specified."},
		{[]string{"hooks", "create", "h1", "--repository", "r", "--region", "us-central1", "--target-uri", "https://x", "--events", "PUSH,BOGUS"},
			"argument --events: BOGUS must be one of [PULL_REQUEST, PULL_REQUEST_COMMENT, PUSH]"},
		{[]string{"issues", "update", "i1", "--repository", "r", "--region", "us-central1"},
			"One of [--title, --body] must be supplied: There are no changes to the issue [i1] for update."},
	} {
		f := &smFake{}
		_, _, err := runSM(t, f, tc.args...)
		if err == nil || err.Error() != tc.want {
			t.Errorf("%v:\nerr  = %v\nwant = %s", tc.args, err, tc.want)
		}
		if len(f.requests) != 0 {
			t.Errorf("%v: requests = %v", tc.args, f.requests)
		}
	}
}

func TestSourceManagerHookUpdateMask(t *testing.T) {
	f := &smFake{}
	if _, _, err := runSM(t, f, "hooks", "update", "h1", "--repository", "r", "--region", "us-central1",
		"--target-uri", "https://x", "--events", "PUSH", "--async"); err != nil {
		t.Fatal(err)
	}
	if want := "PATCH /v1/" + smRepo + "/hooks/h1?updateMask=target_uri%2Cevents"; f.requests[0] != want {
		t.Errorf("requests = %v, want %q", f.requests, want)
	}
	if got, _ := json.Marshal(f.bodies[0]["events"]); string(got) != `["PUSH"]` {
		t.Errorf("events = %s", got)
	}
}

func TestSourceManagerIssuesAndPullRequests(t *testing.T) {
	const issue = smRepo + "/issues/7"
	for _, tc := range []struct {
		name       string
		created    string
		args       []string
		wantReq    string
		wantBody   map[string]any
		wantStderr string
	}{
		{"issue create async", "", []string{"issues", "create", "--repository", "r", "--region", "us-central1", "--title", "T", "--async"},
			"POST /v1/" + smRepo + "/issues?", map[string]any{"title": "T"},
			"Create request issued for issue in repository [" + smRepo + "].\n"},
		{"issue create", issue, []string{"issues", "create", "--repository", smRepo, "--region", "us-central1", "--title", "T", "--body", "B"},
			"POST /v1/" + smRepo + "/issues?", map[string]any{"title": "T", "body": "B"}, "Created [" + issue + "].\n"},
		{"issue close", "", []string{"issues", "close", "7", "--repository", "r", "--region", "us-central1", "--etag", "e1"},
			"POST /v1/" + issue + ":close?", map[string]any{"etag": "e1"}, "Close request completed for [" + issue + "].\n"},
		{"issue comment create", issue + "/issueComments/c1", []string{"issues", "comments", "create", "--issue", "7", "--repository", "r",
			"--region", "us-central1", "--body", "hi"},
			"POST /v1/" + issue + "/issueComments?", map[string]any{"body": "hi"}, "Created [" + issue + "/issueComments/c1].\n"},
		{"pr create", "", []string{"pull-requests", "create", "--repository", "r", "--region", "us-central1", "--title", "T",
			"--base-branch", "main", "--head-branch", "dev", "--async"},
			"POST /v1/" + smRepo + "/pullRequests?", map[string]any{"title": "T", "base": map[string]any{"ref": "main"}, "head": map[string]any{"ref": "dev"}},
			"Create request issued for pull request in repository [" + smRepo + "].\n"},
		{"pr merge async", "", []string{"pull-requests", "merge", "3", "--repository", "r", "--region", "us-central1", "--async"},
			"POST /v1/" + smRepo + "/pullRequests/3:merge?", map[string]any{}, "Merge request issued for [" + smRepo + "/pullRequests/3].\n"},
		{"pr comment update", "", []string{"pull-requests", "comments", "update", "9", "--pull-request", "3", "--repository", "r",
			"--region", "us-central1", "--body", "new", "--async"},
			"PATCH /v1/" + smRepo + "/pullRequests/3/pullRequestComments/9?updateMask=comment.body",
			map[string]any{"name": smRepo + "/pullRequests/3/pullRequestComments/9", "comment": map[string]any{"body": "new"}},
			"Update request issued for [" + smRepo + "/pullRequests/3/pullRequestComments/9].\n"},
		{"pr comments resolve", "", []string{"pull-requests", "comments", "resolve", "--pull-request", "3", "--repository", "r",
			"--region", "us-central1", "--comments", "1,2", "--auto-fill"},
			"POST /v1/" + smRepo + "/pullRequests/3/pullRequestComments:resolve?",
			map[string]any{"names": []any{smRepo + "/pullRequests/3/pullRequestComments/1", smRepo + "/pullRequests/3/pullRequestComments/2"}, "autoFill": true},
			"Resolve comments request completed for [" + smRepo + "/pullRequests/3].\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &smFake{created: tc.created}
			_, stderr, err := runSM(t, f, tc.args...)
			if err != nil {
				t.Fatal(err)
			}
			if f.requests[0] != tc.wantReq {
				t.Errorf("requests = %v, want first %q", f.requests, tc.wantReq)
			}
			if !reflect.DeepEqual(f.bodies[0], tc.wantBody) {
				t.Errorf("body = %v\nwant   %v", f.bodies[0], tc.wantBody)
			}
			if stderr != tc.wantStderr {
				t.Errorf("stderr = %q, want %q", stderr, tc.wantStderr)
			}
		})
	}
}

func TestSourceManagerPRCommentsBatchCreate(t *testing.T) {
	file := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(file, []byte("- comment:\n    body: a\n- pullRequestComment:\n    comment:\n      body: b\n"), 0600); err != nil {
		t.Fatal(err)
	}
	f := &smFake{}
	_, stderr, err := runSM(t, f, "pull-requests", "comments", "batch-create", "--pull-request", "3", "--repository", "r",
		"--region", "us-central1", "--comments-file", file)
	if err != nil {
		t.Fatal(err)
	}
	pr := smRepo + "/pullRequests/3"
	want := map[string]any{"requests": []any{
		map[string]any{"parent": pr, "pullRequestComment": map[string]any{"comment": map[string]any{"body": "a"}}},
		map[string]any{"parent": pr, "pullRequestComment": map[string]any{"comment": map[string]any{"body": "b"}}},
	}}
	if f.requests[0] != "POST /v1/"+pr+"/pullRequestComments:batchCreate?" || !reflect.DeepEqual(f.bodies[0], want) {
		t.Errorf("request = %s %v", f.requests[0], f.bodies[0])
	}
	if wantErr := "Batch create comments request completed for [" + pr + "].\n"; stderr != wantErr {
		t.Errorf("stderr = %q, want %q", stderr, wantErr)
	}

	bad := filepath.Join(t.TempDir(), "bad.yaml")
	if err := os.WriteFile(bad, []byte("a: 1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	_, _, err = runSM(t, &smFake{}, "pull-requests", "comments", "batch-create", "--pull-request", pr, "--region", "us-central1", "--comments-file", bad)
	if want := "Invalid value for [--comments-file]: The comments file must contain a list of comments."; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestSourceManagerListTables(t *testing.T) {
	f := &smFake{lists: map[string]string{
		smRepo + "/hooks": `{"hooks":[{"name":"` + smRepo + `/hooks/h2","targetUri":"https://b","createTime":"2026-12-01T10:00:00Z"},` +
			`{"name":"` + smRepo + `/hooks/h1","targetUri":"https://a","disabled":true,"createTime":"2026-12-02T11:30:00.5Z"}]}`,
		smRepo + "/pullRequests/3:listFileDiffs": `{"fileDiffs":[{"name":"b.go","action":"MODIFIED","sha":"s2"},{"name":"a.go","action":"ADDED","sha":"s1"}]}`,
		smRepo + "/branchRules":                  `{"branchRules":[]}`,
	}}
	stdout, _, err := runSM(t, f, "hooks", "list", "--repository", "r", "--region", "us-central1")
	if err != nil {
		t.Fatal(err)
	}
	want := "HOOK_ID  LOCATION     TARGET_URI  DISABLED  CREATE_TIME\n" +
		"h1       us-central1  https://a   True      2026-12-02T11:30:00\n" +
		"h2       us-central1  https://b   False     2026-12-01T10:00:00\n"
	if stdout != want {
		t.Errorf("hooks list =\n%s\nwant\n%s", stdout, want)
	}
	stdout, _, err = runSM(t, f, "pull-requests", "list-file-diffs", "3", "--repository", "r", "--region", "us-central1")
	if err != nil {
		t.Fatal(err)
	}
	want = "FILE_PATH  ACTION    SHA\na.go       ADDED     s1\nb.go       MODIFIED  s2\n"
	if stdout != want {
		t.Errorf("list-file-diffs =\n%s\nwant\n%s", stdout, want)
	}
	_, stderr, err := runSM(t, f, "branch-rules", "list", "--repository", "r", "--region", "us-central1")
	if err != nil || stderr != "Listed 0 items.\n" {
		t.Errorf("branch-rules list: err %v, stderr %q", err, stderr)
	}
}
