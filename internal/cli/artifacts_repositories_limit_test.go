package cli

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	artifactregistry "google.golang.org/api/artifactregistry/v1"
)

func TestListArtReposLimit(t *testing.T) {
	// Three pages of two repositories each.
	pages := map[string]*artifactregistry.ListRepositoriesResponse{}
	for i, tok := range []string{"", "p2", "p3"} {
		next := ""
		if i < 2 {
			next = fmt.Sprintf("p%d", i+2)
		}
		pages[tok] = &artifactregistry.ListRepositoriesResponse{
			Repositories:  []*artifactregistry.Repository{{Name: fmt.Sprintf("r%da", i)}, {Name: fmt.Sprintf("r%db", i)}},
			NextPageToken: next,
		}
	}
	for _, tc := range []struct {
		pageSize, limit int64
		wantN           int
		wantSizes       []int64
	}{
		{0, 0, 6, []int64{0, 0, 0}},
		{0, 3, 3, []int64{0, 0}},
		{2, 3, 3, []int64{2, 1}},
		{5, 1, 1, []int64{1}},
		{0, 10, 6, []int64{0, 0, 0}},
	} {
		var sizes []int64
		got, err := listArtRepos(func(size int64, token string) (*artifactregistry.ListRepositoriesResponse, error) {
			sizes = append(sizes, size)
			return pages[token], nil
		}, tc.pageSize, tc.limit)
		if err != nil || len(got) != tc.wantN || fmt.Sprint(sizes) != fmt.Sprint(tc.wantSizes) {
			t.Errorf("page-size %d limit %d: got %d repos, sizes %v, %v; want %d, %v",
				tc.pageSize, tc.limit, len(got), sizes, err, tc.wantN, tc.wantSizes)
		}
	}
}

func TestArtifactsRepositoriesListLimitFlag(t *testing.T) {
	grp := newArtifactsCmds(legacyTestInvocation())
	if grp.artifactsRepositoriesListCmd.Flags().Lookup("limit") == nil {
		t.Error("repositories list: missing --limit")
	}
}

func TestArtServiceAccountADC(t *testing.T) {
	key := map[string]any{
		"type": "service_account", "project_id": "p", "client_email": "sa@p.iam.gserviceaccount.com",
		"private_key_id": "kid", "private_key": "-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----\n",
		"client_id": "123", "auth_uri": "https://accounts.google.com/o/oauth2/auth",
	}
	got, err := artServiceAccountADC(key, "")
	if err != nil {
		t.Fatal(err)
	}
	// json.dumps(adc, sort_keys=True, indent=2, separators=(",", ": ")).
	want := `{
  "client_email": "sa@p.iam.gserviceaccount.com",
  "client_id": "123",
  "private_key": "-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----\n",
  "private_key_id": "kid",
  "token_uri": "https://oauth2.googleapis.com/token",
  "type": "service_account",
  "universe_domain": "googleapis.com"
}`
	if string(got) != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	key["token_uri"] = "https://example.com/token"
	if got, _ := artServiceAccountADC(key, ""); !json.Valid(got) || !strings.Contains(string(got), "\n"+`  "token_uri": "https://example.com/token",`+"\n") {
		t.Errorf("key token_uri not kept: %s", got)
	}
	if got, _ := artServiceAccountADC(key, "https://host/token"); !strings.Contains(string(got), "\n"+`  "token_uri": "https://host/token",`+"\n") {
		t.Errorf("auth/token_host not preferred: %s", got)
	}
	delete(key, "client_id")
	if got, _ := artServiceAccountADC(key, ""); !strings.Contains(string(got), "\n"+`  "client_id": null,`+"\n") {
		t.Errorf("missing client_id not null: %s", got)
	}
}

func TestGetServiceAccountCredsActiveAccountADC(t *testing.T) {
	dir := t.TempDir()
	key := `{"type":"service_account","client_email":"sa@p.iam.gserviceaccount.com","private_key_id":"kid","private_key":"k","client_id":"1","token_uri":"https://oauth2.googleapis.com/token","project_id":"p"}`
	for path, data := range map[string]string{
		"credentials/sa@p.iam.gserviceaccount.com.json": key,
		"configurations/config_default":                 "[core]\naccount = sa@p.iam.gserviceaccount.com\n",
	} {
		full := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	inv, _, _ := newTestInvocation(t, map[string]string{"CLOUDSDK_CONFIG": dir}, "")
	got, err := newArtifactsCmds(inv).getServiceAccountCreds("")
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(key), &parsed); err != nil {
		t.Fatal(err)
	}
	want, _ := artServiceAccountADC(parsed, "")
	if got != base64.StdEncoding.EncodeToString(want) {
		dec, _ := base64.StdEncoding.DecodeString(got)
		t.Errorf("got %s, want %s", dec, want)
	}
}
