package cli

import (
	"bytes"
	"strings"
	"testing"

	cloudkms "google.golang.org/api/cloudkms/v1"
	"google.golang.org/api/googleapi"
)

func TestEmitKmsLocationsTable(t *testing.T) {
	var out, errOut bytes.Buffer
	locs := []*cloudkms.Location{
		{LocationId: "us-east1", Metadata: googleapi.RawMessage(`{"hsmAvailable":true,"ekmAvailable":true,"hsmSingleTenantAvailable":true}`)},
		{LocationId: "global", Metadata: googleapi.RawMessage(`{"hsmAvailable":false,"ekmAvailable":false}`)},
	}
	if err := emitKmsLocationsTable(&out, &errOut, locs); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"LOCATION_ID", "HSM_AVAILABLE", "EKM_AVAILABLE", "HSM_SINGLE_TENANT_AVAILABLE"},
		{"us-east1", "True", "True", "True"},
		{"global", "False", "False"},
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != len(want) {
		t.Fatalf("output:\n%s", out.String())
	}
	for i, w := range want {
		if got := strings.Join(strings.Fields(lines[i]), " "); got != strings.Join(w, " ") {
			t.Errorf("line %d = %q, want %q", i, got, w)
		}
	}

	out.Reset()
	if err := emitKmsLocationsTable(&out, &errOut, nil); err != nil || out.Len() != 0 || errOut.String() != "Listed 0 items.\n" {
		t.Errorf("empty: out=%q err=%q %v", out.String(), errOut.String(), err)
	}
}

func TestKmsAlgorithmEnum(t *testing.T) {
	for in, want := range map[string]string{
		"kem-ecdh-p256":               "KEM_ECDH_P256",
		"kem-ecdh-p384":               "KEM_ECDH_P384",
		"google-symmetric-encryption": "GOOGLE_SYMMETRIC_ENCRYPTION",
		"EC_SIGN_P256_SHA256":         "EC_SIGN_P256_SHA256",
	} {
		if got := kmsAlgorithmEnum(in); got != want {
			t.Errorf("kmsAlgorithmEnum(%q) = %q, want %q", in, got, want)
		}
	}
}
