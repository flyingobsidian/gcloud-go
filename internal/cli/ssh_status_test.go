package cli

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// sshFakeAPI serves an instance with an external IP in a project without
// OS Login, and accepts project metadata updates.
type sshFakeAPI struct{ requests []string }

func (f *sshFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/compute/v1"), "/")
	f.requests = append(f.requests, r.Method+" "+p)
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodGet && strings.HasSuffix(p, "/instances/vm1"):
		fmt.Fprint(w, `{"name":"vm1","status":"RUNNING","networkInterfaces":[{"accessConfigs":[{"natIP":"203.0.113.5"}]}]}`)
	case r.Method == http.MethodGet && p == "projects/p":
		fmt.Fprint(w, `{"name":"p","commonInstanceMetadata":{"fingerprint":"f"}}`)
	case r.Method == http.MethodPost && strings.HasSuffix(p, "/setCommonInstanceMetadata"):
		fmt.Fprint(w, `{"name":"op1","status":"DONE"}`)
	case r.Method == http.MethodGet && strings.Contains(p, "/operations/"):
		fmt.Fprint(w, `{"name":"op1","status":"DONE"}`)
	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":{"code":404,"message":"not found"}}`)
	}
}

// fakeSSHBinaries puts an ssh that exits 0 and an ssh-keygen that writes
// the -f key pair on PATH.
func fakeSSHBinaries(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	scripts := map[string]string{
		"ssh": "#!/bin/sh\nexit 0\n",
		"ssh-keygen": "#!/bin/sh\nwhile [ $# -gt 0 ]; do if [ \"$1\" = -f ]; then f=$2; fi; shift; done\n" +
			"echo priv > \"$f\"; echo 'ssh-rsa AAAA test' > \"$f.pub\"\n",
	}
	for name, body := range scripts {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
}

func TestComputeSSHUsingKeyMessage(t *testing.T) {
	fakeSSHBinaries(t)
	key := filepath.Join(t.TempDir(), "mykey")
	if err := os.WriteFile(key, []byte("priv"), 0600); err != nil {
		t.Fatal(err)
	}
	inv, _, stderr := newFakeAPIInvocation(t, &sshFakeAPI{})
	if err := runInvocation(inv, "compute", "ssh", "vm1", "--project", "p", "--zone", "z", "--ssh-key-file", key); err != nil {
		t.Fatal(err)
	}
	if want := "Using private SSH key [" + key + "] to log in.\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
}

func TestComputeSSHPlainAndDryRunNoKeyMessage(t *testing.T) {
	fakeSSHBinaries(t)
	for _, flag := range []string{"--plain", "--dry-run"} {
		key := filepath.Join(t.TempDir(), "mykey")
		if err := os.WriteFile(key, []byte("priv"), 0600); err != nil {
			t.Fatal(err)
		}
		inv, _, stderr := newFakeAPIInvocation(t, &sshFakeAPI{})
		if err := runInvocation(inv, "compute", "ssh", "vm1", "--project", "p", "--zone", "z", "--ssh-key-file", key, flag); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(stderr.String(), "Using private SSH key") {
			t.Errorf("%s: stderr = %q, want no key message", flag, stderr)
		}
	}
}

func TestComputeSSHKeyGenerationAndUploadMessages(t *testing.T) {
	if testing.Short() {
		t.Skip("waits for key propagation")
	}
	fakeSSHBinaries(t)
	api := &sshFakeAPI{}
	inv, _, stderr := newFakeAPIInvocation(t, api)
	if err := runInvocation(inv, "compute", "ssh", "alice@vm1", "--project", "p", "--zone", "z"); err != nil {
		t.Fatal(err)
	}
	got := stderr.String()
	// The home directory is unusable in tests, so the key lands in a
	// temporary directory; find its path from the message.
	i := strings.Index(got, "Generated SSH keys at [")
	if i < 0 {
		t.Fatalf("stderr = %q, want the key generation message", got)
	}
	rest := got[i+len("Generated SSH keys at ["):]
	keyPath := rest[:strings.Index(rest, "]")]
	for _, want := range []string{
		"Generated SSH keys at [" + keyPath + "] and [" + keyPath + ".pub].\n",
		"Updating project ssh metadata...\n",
		"Using private SSH key [",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("stderr = %q, want %q", got, want)
		}
	}
	// gcloud-python 595.0.0 dropped the metadata upload message.
	if strings.Contains(got, "to project metadata.") {
		t.Errorf("stderr = %q, want no metadata upload message", got)
	}
}
