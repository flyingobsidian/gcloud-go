package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// spannerUpdateFake records requests and answers database patches with a
// finished operation whose response is the database.
func spannerUpdateFake(reqs *[]string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*reqs = append(*reqs, strings.TrimSpace(r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery+" "+string(b)))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name": "projects/p/instances/i/databases/d/operations/op1", "done": true,
			"response": map[string]any{"@type": "type.googleapis.com/google.spanner.admin.database.v1.Database",
				"name": "projects/p/instances/i/databases/d", "state": "READY"},
		})
	})
}

func TestSpannerDatabasesUpdateFlags(t *testing.T) {
	const db = "/v1/projects/p/instances/i/databases/d"
	notice := func(prefix, target string) string {
		return prefix + "Existing data is re-encrypted in the background, which can take several hours. " +
			"To wait until re-encryption finishes, run:\n" +
			"  $ gcloud alpha spanner databases wait-for-reencryption d --instance=i --project=p " + target + "\n" +
			"Do not disable or destroy the previous KMS key(s) until re-encryption finishes. " +
			"Backups are not re-encrypted; keep the key(s) they were created with until those backups are deleted or expire.\n"
	}
	for _, tc := range []struct {
		args       []string
		wantReq    string
		wantStderr string
	}{
		{[]string{"--enable-drop-protection"},
			"PATCH " + db + "?alt=json&prettyPrint=false&updateMask=enable_drop_protection {\"enableDropProtection\":true,\"name\":\"projects/p/instances/i/databases/d\"}",
			"Updating database....done.\n"},
		{[]string{"--no-enable-drop-protection"},
			"PATCH " + db + "?alt=json&prettyPrint=false&updateMask=enable_drop_protection {\"enableDropProtection\":false,\"name\":\"projects/p/instances/i/databases/d\"}",
			"Updating database....done.\n"},
		{[]string{"--kms-keys=k1, k2"},
			"PATCH " + db + "?alt=json&prettyPrint=false&updateMask=encryption_config {\"encryptionConfig\":{\"kmsKeyNames\":[\"k1\",\"k2\"]},\"name\":\"projects/p/instances/i/databases/d\"}",
			"Updating database....done.\n" + notice("Database encryption configuration updated. ", "--kms-keys=k1,k2")},
		{[]string{"--clear-kms-keys", "--async"},
			"PATCH " + db + "?alt=json&prettyPrint=false&updateMask=encryption_config {\"encryptionConfig\":null,\"name\":\"projects/p/instances/i/databases/d\"}",
			notice("Encryption update request issued. ", "--clear-kms-keys")},
	} {
		var reqs []string
		inv, _, stderr := newFakeAPIInvocation(t, spannerUpdateFake(&reqs))
		args := append([]string{"spanner", "databases", "update", "d", "--instance=i", "--project=p"}, tc.args...)
		if err := runInvocation(inv, args...); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		if len(reqs) == 0 || reqs[0] != tc.wantReq {
			t.Errorf("%v: requests = %q, want first %q", tc.args, reqs, tc.wantReq)
		}
		if stderr.String() != tc.wantStderr {
			t.Errorf("%v: stderr = %q, want %q", tc.args, stderr.String(), tc.wantStderr)
		}
	}
}

func TestSpannerDatabasesUpdateFlagErrors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "No updates requested. Need to specify at least one of --[no-]enable-drop-protection, --kms-keys, or --clear-kms-keys."},
		{[]string{"--kms-keys=k1", "--clear-kms-keys"}, "Multiple updates requested. Please specify only one flag."},
		{[]string{"--config-file=x.yaml", "--clear-kms-keys"}, "--config-file cannot be combined with --[no-]enable-drop-protection, --kms-keys, --clear-kms-keys or --async"},
	} {
		var reqs []string
		inv, _, _ := newFakeAPIInvocation(t, spannerUpdateFake(&reqs))
		args := append([]string{"spanner", "databases", "update", "d", "--instance=i", "--project=p"}, tc.args...)
		if err := runInvocation(inv, args...); err == nil || err.Error() != tc.want {
			t.Errorf("%v: err = %v, want %q", tc.args, err, tc.want)
		}
		if len(reqs) != 0 {
			t.Errorf("%v: unexpected requests %q", tc.args, reqs)
		}
	}
}
