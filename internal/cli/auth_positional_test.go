package cli

import (
	"strings"
	"testing"
)

// Since gcloud-python 594.0.0 the ACCOUNT_NAME positional takes precedence
// over --account, even when --account comes after it.
func TestAuthPrintAccessTokenPositionalWins(t *testing.T) {
	inv, stdout, _ := newFakeAPIInvocation(t, nil)
	if err := runInvocation(inv, "auth", "print-access-token", "user@example.com", "--account=nobody@example.com"); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(stdout.String()) != "fake-token" {
		t.Errorf("stdout = %q, want fake-token", stdout)
	}
}
