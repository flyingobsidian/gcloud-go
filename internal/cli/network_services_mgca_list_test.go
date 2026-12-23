package cli

import (
	"bytes"
	"strings"
	"testing"

	networkservices "google.golang.org/api/networkservices/v1"
)

func TestNsMgcaDefaultTable(t *testing.T) {
	var buf bytes.Buffer
	rows := nsMgcaTableRows([]*networkservices.MulticastGroupConsumerActivation{{
		Name:                          "projects/p/locations/us-central1-a/multicastGroupConsumerActivations/a1",
		CreateTime:                    "2026-12-01T10:00:00Z",
		MulticastConsumerAssociation:  "projects/p/locations/us-central1-a/multicastConsumerAssociations/mca",
		MulticastGroupRangeActivation: "projects/p/locations/us-central1-a/multicastGroupRangeActivations/r1",
	}})
	if err := emitFormattedTo(&buf, rows, nsMgcaListFormat); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	want := []string{
		"NAME CREATE_TIME MULTICAST_CONSUMER_ASSOCIATION MULTICAST_GROUP_RANGE_ACTIVATION",
		"a1 2026-12-01T10:00:00Z projects/p/locations/us-central1-a/multicastConsumerAssociations/mca projects/p/locations/us-central1-a/multicastGroupRangeActivations/r1",
	}
	if len(lines) != len(want) {
		t.Fatalf("got\n%s", buf.String())
	}
	for i, w := range want {
		if got := strings.Join(strings.Fields(lines[i]), " "); got != w {
			t.Errorf("line %d = %q, want %q", i, got, w)
		}
	}
}
