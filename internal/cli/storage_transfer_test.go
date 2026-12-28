package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
)

// storageFakeObjects serves a fake Cloud Storage JSON API holding objects
// (bucket/name -> content). It records each request as "METHOD path" plus
// its body (media uploads with the /upload/storage/v1 prefix removed).
type storageFakeObjects struct {
	mu      sync.Mutex
	objects map[string]string
	reqs    []string
	bodies  []string
}

func (f *storageFakeObjects) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	data, _ := io.ReadAll(r.Body)
	// Media uploads go to /upload/storage/v1/b/BUCKET/o.
	urlPath := strings.TrimPrefix(r.URL.Path, "/upload/storage/v1")
	f.reqs = append(f.reqs, r.Method+" "+urlPath)
	f.bodies = append(f.bodies, string(data))
	w.Header().Set("Content-Type", "application/json")
	parts := strings.SplitN(strings.TrimPrefix(urlPath, "/"), "/", 4) // b, BUCKET, o, NAME...
	if len(parts) < 3 || parts[0] != "b" || parts[2] != "o" {
		http.NotFound(w, r)
		return
	}
	bucket := parts[1]
	switch {
	case r.Method == http.MethodGet && len(parts) == 3:
		prefix := r.URL.Query().Get("prefix")
		var items []map[string]string
		for key := range f.objects {
			b, name, _ := strings.Cut(key, "/")
			if b == bucket && strings.HasPrefix(name, prefix) {
				items = append(items, map[string]string{"bucket": b, "name": name})
			}
		}
		sort.Slice(items, func(i, j int) bool { return items[i]["name"] < items[j]["name"] })
		_ = json.NewEncoder(w).Encode(map[string]any{"items": items})
	case r.Method == http.MethodGet && r.URL.Query().Get("alt") == "media":
		content, ok := f.objects[bucket+"/"+parts[3]]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(w, content)
	case r.Method == http.MethodGet:
		_ = json.NewEncoder(w).Encode(map[string]any{
			"bucket": bucket, "name": parts[3], "contentType": "text/plain",
			"cacheControl": "no-cache", "storageClass": "STANDARD", "metadata": map[string]string{"k": "v"},
		})
	case r.Method == http.MethodPost && len(parts) == 3: // upload
		_ = json.NewEncoder(w).Encode(map[string]any{"bucket": bucket, "name": r.URL.Query().Get("name")})
	case r.Method == http.MethodPost: // NAME/copyTo/b/DB/o/DO
		_ = json.NewEncoder(w).Encode(map[string]any{"bucket": bucket, "name": parts[3]})
	case r.Method == http.MethodDelete:
		w.WriteHeader(http.StatusNoContent)
	default:
		http.NotFound(w, r)
	}
}

func (f *storageFakeObjects) requests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.reqs...)
}

// runStorage runs a storage command against fake and returns stdout, stderr.
func runStorage(t *testing.T, fake *storageFakeObjects, args ...string) (string, string, error) {
	t.Helper()
	inv, stdout, stderr := newFakeAPIInvocation(t, fake)
	err := runInvocation(inv, append([]string{"storage"}, args...)...)
	return stdout.String(), stderr.String(), err
}

func TestStorageStorageClassRejectsLocalDestination(t *testing.T) {
	dir := t.TempDir()
	for _, cmd := range []string{"cp", "rsync"} {
		fake := &storageFakeObjects{objects: map[string]string{}}
		_, _, err := runStorage(t, fake, cmd, "gs://bk/p", dir, "--storage-class", "NEARLINE")
		want := "Cannot specify storage class for a non-cloud destination: file://" + dir
		if err == nil || err.Error() != want {
			t.Errorf("%s: err = %v, want %q", cmd, err, want)
		}
		if reqs := fake.requests(); len(reqs) != 0 {
			t.Errorf("%s: requests = %v, want none", cmd, reqs)
		}
	}
}

func TestStorageCpStorageClassShorthand(t *testing.T) {
	fake := &storageFakeObjects{objects: map[string]string{}}
	if _, _, err := runStorage(t, fake, "cp", "gs://bk/p", t.TempDir(), "-s", "NEARLINE"); err == nil ||
		!strings.Contains(err.Error(), "Cannot specify storage class") {
		t.Errorf("err = %v, want the non-cloud destination error", err)
	}
}

func TestStorageRsyncStorageClassUpload(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "a.txt"), []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	fake := &storageFakeObjects{objects: map[string]string{}}
	if _, _, err := runStorage(t, fake, "rsync", src, "gs://bk/dst", "--storage-class", "NEARLINE"); err != nil {
		t.Fatal(err)
	}
	var upload string
	for i, r := range fake.requests() {
		if r == "POST /b/bk/o" {
			upload = fake.bodies[i]
		}
	}
	if !strings.Contains(upload, `"storageClass":"NEARLINE"`) || !strings.Contains(upload, `"name":"dst/a.txt"`) {
		t.Errorf("upload body = %q, want dst/a.txt with storageClass NEARLINE", upload)
	}
}

func TestStorageRsyncStorageClassCloudCopy(t *testing.T) {
	fake := &storageFakeObjects{objects: map[string]string{"src/p/a.txt": "hello"}}
	if _, _, err := runStorage(t, fake, "rsync", "gs://src/p", "gs://dst/q", "--storage-class", "NEARLINE"); err != nil {
		t.Fatal(err)
	}
	var copyBody string
	for i, r := range fake.requests() {
		if r == "POST /b/src/o/p/a.txt/copyTo/b/dst/o/q/a.txt" {
			copyBody = fake.bodies[i]
		}
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(copyBody), &got); err != nil {
		t.Fatalf("copy body %q: %v (requests %v)", copyBody, err, fake.requests())
	}
	if got["storageClass"] != "NEARLINE" || got["contentType"] != "text/plain" || got["cacheControl"] != "no-cache" {
		t.Errorf("copy body = %v, want the source metadata with storageClass NEARLINE", got)
	}
}

func TestStorageCopyWithoutStorageClassSendsNoBody(t *testing.T) {
	fake := &storageFakeObjects{objects: map[string]string{"src/a.txt": "hello"}}
	if _, _, err := runStorage(t, fake, "cp", "gs://src/a.txt", "gs://dst/b.txt"); err != nil {
		t.Fatal(err)
	}
	if reqs := fake.requests(); len(reqs) != 1 || reqs[0] != "POST /b/src/o/a.txt/copyTo/b/dst/o/b.txt" {
		t.Errorf("requests = %v, want only the copy", reqs)
	}
}

func TestStorageCpRecursiveSkipsDownloadsOutsideDestination(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "out")
	if err := os.Mkdir(dst, 0700); err != nil {
		t.Fatal(err)
	}
	fake := &storageFakeObjects{objects: map[string]string{
		"bk/p/ok.txt":         "ok",
		"bk/p/../evil.txt":    "evil",
		"bk/p/a/../inner.txt": "inner",
	}}
	_, stderr, err := runStorage(t, fake, "cp", "-r", "gs://bk/p", dst)
	if err != nil {
		t.Fatal(err)
	}
	want := "Skipping copy of source URL gs://bk/p/../evil.txt because it would be copied outside the expected destination directory: " + dst + ".\n"
	if stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dst), "evil.txt")); !os.IsNotExist(err) {
		t.Errorf("evil.txt written outside the destination (stat err %v)", err)
	}
	for _, name := range []string{"ok.txt", "inner.txt"} {
		if _, err := os.Stat(filepath.Join(dst, name)); err != nil {
			t.Errorf("%s not downloaded: %v", name, err)
		}
	}
}

func TestStorageMvIntoDirectorySkipsDotDotAndKeepsSource(t *testing.T) {
	dst := t.TempDir()
	fake := &storageFakeObjects{objects: map[string]string{"bk/p/..": "x"}}
	_, stderr, err := runStorage(t, fake, "mv", "gs://bk/p/..", dst)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stderr, "Skipping copy of source URL gs://bk/p/.. because") {
		t.Errorf("stderr = %q, want the skip message", stderr)
	}
	for _, r := range fake.requests() {
		if strings.HasPrefix(r, "DELETE ") || strings.Contains(r, "GET /b/bk/o/p/..") {
			t.Errorf("unexpected request %q for a skipped move", r)
		}
	}
}

func TestStorageRsyncSkipsDownloadsOutsideDestination(t *testing.T) {
	dst := t.TempDir()
	fake := &storageFakeObjects{objects: map[string]string{
		"bk/p/ok.txt":      "ok",
		"bk/p/../evil.txt": "evil",
	}}
	_, stderr, err := runStorage(t, fake, "rsync", "-r", "gs://bk/p", dst)
	if err != nil {
		t.Fatal(err)
	}
	abs, _ := filepath.Abs(dst)
	want := "Skipping copy of source URL gs://bk/p/../evil.txt because it would be copied outside the expected destination directory: " + abs + ".\n"
	if stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
	if _, err := os.Stat(filepath.Join(dst, "ok.txt")); err != nil {
		t.Errorf("ok.txt not downloaded: %v", err)
	}
}

func TestStorageDownloadOutside(t *testing.T) {
	dir := t.TempDir()
	for rel, want := range map[string]bool{
		"a.txt":        false,
		"a/b.txt":      false,
		"a/../b.txt":   false,
		"/a.txt":       false,
		"..":           true,
		".":            true,
		"../a.txt":     true,
		"/../a.txt":    true,
		"a/../../b":    true,
		"a/../..":      true,
		"../" + "x/..": true,
	} {
		if got := storageDownloadOutside(dir, rel); got != want {
			t.Errorf("storageDownloadOutside(%q) = %v, want %v", rel, got, want)
		}
	}
}
