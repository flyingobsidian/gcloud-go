package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// fakeCRM serves the Cloud Resource Manager v1 call used by projects list,
// the v3 calls used by projects describe and get-ancestors, and organizations list and describe. Every
// project has the ID it is asked for and sits in folder 10, which is in
// organization 20; every organization has the ID it is asked for.
func fakeCRM(t *testing.T) http.Handler {
	t.Helper()
	write := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fake-token" {
			http.Error(w, "unauthenticated", http.StatusUnauthorized)
			return
		}
		switch p := r.URL.Path; {
		case p == "/v1/projects":
			write(w, map[string]any{"projects": []map[string]any{
				{"projectNumber": "222", "projectId": "beta-proj", "name": "Beta", "lifecycleState": "ACTIVE"},
				{"projectNumber": "111", "projectId": "alpha-proj", "name": "Alpha", "lifecycleState": "ACTIVE", "tags": map[string]string{"environment": "Production"}},
			}})
		case p == "/v3/projects" && r.URL.Query().Get("parent") == "organizations/20":
			write(w, map[string]any{"projects": []map[string]any{
				{"name": "projects/333", "projectId": "gamma-proj", "displayName": "Gamma", "state": "ACTIVE"},
			}})
		case strings.HasPrefix(p, "/v3/projects/"):
			id := strings.TrimPrefix(p, "/v3/projects/")
			write(w, map[string]any{"name": "projects/" + id, "projectId": id, "parent": "folders/10"})
		case p == "/v3/organizations:search":
			write(w, map[string]any{"organizations": []map[string]any{
				{"name": "organizations/20", "displayName": "example.com", "directoryCustomerId": "C01"},
			}})
		case strings.HasPrefix(p, "/v3/organizations/"):
			id := strings.TrimPrefix(p, "/v3/organizations/")
			write(w, map[string]any{"name": "organizations/" + id, "displayName": "org-" + id})
		case p == "/v3/folders/10":
			write(w, map[string]any{"name": "folders/10", "parent": "organizations/20"})
		default:
			http.NotFound(w, r)
		}
	})
}

func TestProjectsListInProcess(t *testing.T) {
	inv, stdout, _ := newFakeAPIInvocation(t, fakeCRM(t))
	if err := runInvocation(inv, "projects", "list"); err != nil {
		t.Fatal(err)
	}
	want := "PROJECT_ID  NAME   PROJECT_NUMBER  ENVIRONMENT\n" +
		"alpha-proj  Alpha  111             Production\n" +
		"beta-proj   Beta   222\n"
	if got := stdout.String(); got != want {
		t.Errorf("projects list:\n%s\nwant:\n%s", got, want)
	}

	stdout.Reset()
	if err := runInvocation(inv, "projects", "list", "--format=json"); err != nil {
		t.Fatal(err)
	}
	var projects []map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &projects); err != nil {
		t.Fatalf("projects list --format=json is not JSON: %v\n%s", err, stdout.String())
	}
	if len(projects) != 2 || projects[0]["projectId"] != "beta-proj" || projects[0]["projectNumber"] != "222" {
		t.Errorf("projects list --format=json = %v", projects)
	}

	stdout.Reset()
	if err := runInvocation(inv, "projects", "list", "--organization=20"); err != nil {
		t.Fatal(err)
	}
	want = "PROJECT_ID  NAME   PROJECT_NUMBER  ENVIRONMENT\n" +
		"gamma-proj  Gamma  333\n"
	if got := stdout.String(); got != want {
		t.Errorf("projects list --organization=20:\n%s\nwant:\n%s", got, want)
	}
}

// TestProjectsListFilter checks that --filter is split into a v1 server
// filter and a client-side filter as gcloud-python does, and that the global
// --format, --sort-by, --limit and --uri apply (#2231).
func TestProjectsListFilter(t *testing.T) {
	var gotFilter string
	var mu sync.Mutex
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/projects" {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		gotFilter = r.URL.Query().Get("filter")
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"projects": []map[string]any{
			{"projectNumber": "3", "projectId": "fo-gcloud-go", "name": "fo-gcloud-go", "lifecycleState": "ACTIVE"},
			{"projectNumber": "1", "projectId": "fo-flashcards", "name": "fo-flashcards", "lifecycleState": "ACTIVE"},
			{"projectNumber": "2", "projectId": "fo-vertex", "name": "fo-vertex", "lifecycleState": "ACTIVE"},
		}})
	})
	newInv := newFakeAPIFactory(t, api)
	cases := []struct {
		name         string
		args         []string
		serverFilter string
		stdout       string
		stderr       string
	}{
		{
			name:         "no filter",
			args:         []string{"--format=value(projectId)"},
			serverFilter: "lifecycleState:ACTIVE",
			stdout:       "fo-gcloud-go\nfo-flashcards\nfo-vertex\n",
		},
		{
			name:         "NOT is server-side",
			args:         []string{"--format=value(projectId)", "--filter=NOT projectId:fo"},
			serverFilter: "lifecycleState:ACTIVE AND (NOT id:fo)",
			stdout:       "fo-gcloud-go\nfo-flashcards\nfo-vertex\n",
		},
		{
			name:         "minus is server-side",
			args:         []string{"--format=value(projectId)", "--filter=-projectId:fo"},
			serverFilter: "lifecycleState:ACTIVE AND (NOT id:fo)",
			stdout:       "fo-gcloud-go\nfo-flashcards\nfo-vertex\n",
		},
		{
			name:         "implicit AND",
			args:         []string{"--format=value(projectId)", "--filter=-projectId:gcloud-go projectId:fo"},
			serverFilter: "lifecycleState:ACTIVE AND (NOT id:gcloud-go AND id:fo)",
			stdout:       "fo-gcloud-go\nfo-flashcards\nfo-vertex\n",
		},
		{
			name:         "lifecycleState given",
			args:         []string{"--format=value(projectId)", "--filter=lifecycle_state:DELETE_REQUESTED"},
			serverFilter: "lifecycleState:DELETE_REQUESTED",
			stdout:       "fo-gcloud-go\nfo-flashcards\nfo-vertex\n",
		},
		{
			name:         "regex is client-side",
			args:         []string{"--format=value(projectId)", "--filter=name~^fo-[fv]"},
			serverFilter: "lifecycleState:ACTIVE",
			stdout:       "fo-flashcards\nfo-vertex\n",
		},
		{
			name:         "partial rewrite",
			args:         []string{"--format=value(projectId)", "--filter=projectNumber!=9 name~flash"},
			serverFilter: "lifecycleState:ACTIVE AND (NOT (projectNumber=9))",
			stdout:       "fo-flashcards\n",
		},
		{
			name:         "default table, no match",
			args:         []string{"--filter=name~zzz"},
			serverFilter: "lifecycleState:ACTIVE",
			stderr:       "Listed 0 items.\n",
		},
		{
			name:         "json, no match",
			args:         []string{"--filter=name~zzz", "--format=json"},
			serverFilter: "lifecycleState:ACTIVE",
			stdout:       "[]\n",
		},
		{
			name:         "sort-by before limit",
			args:         []string{"--sort-by=~projectId", "--limit=2", "--filter=name~fo", "--format=value(projectId)"},
			serverFilter: "lifecycleState:ACTIVE",
			stdout:       "fo-vertex\nfo-gcloud-go\n",
		},
		{
			name:         "default table sorts after limit",
			args:         []string{"--limit=2"},
			serverFilter: "lifecycleState:ACTIVE",
			stdout: "PROJECT_ID     NAME           PROJECT_NUMBER  ENVIRONMENT\n" +
				"fo-flashcards  fo-flashcards  1\n" +
				"fo-gcloud-go   fo-gcloud-go   3\n",
		},
		{
			name:         "uri",
			args:         []string{"--uri", "--limit=1"},
			serverFilter: "lifecycleState:ACTIVE",
			stdout:       "https://cloudresourcemanager.googleapis.com/v1/projects/fo-gcloud-go\n",
		},
		{
			name:         "info log",
			args:         []string{"--verbosity=info", "--filter=projectId:fo-vertex name~x", "--format=value(projectId)"},
			serverFilter: "lifecycleState:ACTIVE AND (id:fo-vertex)",
			stdout:       "fo-vertex\n",
			stderr:       "INFO: client_filter=\"projectId:fo-vertex name~x\" server_filter=\"id:fo-vertex\"\n",
		},
		{
			name:         "yaml",
			args:         []string{"--format=yaml", "--limit=1"},
			serverFilter: "lifecycleState:ACTIVE",
			stdout: "---\nlifecycleState: ACTIVE\nname: fo-gcloud-go\nprojectId: fo-gcloud-go\n" +
				"projectNumber: '3'\n",
		},
		{
			name:         "uri json",
			args:         []string{"--uri", "--limit=1", "--format=json"},
			serverFilter: "lifecycleState:ACTIVE",
			stdout:       "[\n  \"https://cloudresourcemanager.googleapis.com/v1/projects/fo-gcloud-go\"\n]\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			inv, stdout, stderr := newInv()
			if err := runInvocation(inv, append([]string{"projects", "list"}, c.args...)...); err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			defer mu.Unlock()
			if gotFilter != c.serverFilter {
				t.Errorf("server filter = %q, want %q", gotFilter, c.serverFilter)
			}
			if got := stdout.String(); got != c.stdout {
				t.Errorf("stdout:\n%s\nwant:\n%s", got, c.stdout)
			}
			if got := stderr.String(); got != c.stderr {
				t.Errorf("stderr = %q, want %q", got, c.stderr)
			}
		})
	}
}

func TestProjectsConcurrentInProcess(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() {
			inv, stdout, _ := newFakeAPIInvocation(t, fakeCRM(t))
			id := fmt.Sprintf("project-%02d", i)
			if err := runInvocation(inv, "projects", "get-ancestors", id); err != nil {
				t.Error(err)
				return
			}
			want := fmt.Sprintf("%-40s %s\n%-40s %s\n%-40s %s\n%-40s %s\n",
				"ID", "TYPE", id, "project", "10", "folder", "20", "organization")
			if got := stdout.String(); got != want {
				t.Errorf("get-ancestors %s:\n%s\nwant:\n%s", id, got, want)
			}
		})
	}
	wg.Wait()
}

func TestProjectsDescribeError(t *testing.T) {
	inv, _, _ := newFakeAPIInvocation(t, http.NotFoundHandler())
	err := runInvocation(inv, "projects", "describe", "missing-proj")
	if err == nil || !strings.Contains(err.Error(), "describing project") {
		t.Errorf("err = %v, want a describing project error", err)
	}
}
