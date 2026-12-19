package cli

import "testing"

func TestPCACAListFilter(t *testing.T) {
	for _, tc := range []struct{ caType, filter, want string }{
		{pcaCATypeSubordinate, "", "type:SUBORDINATE"},
		{pcaCATypeSubordinate, "state:ENABLED OR state:STAGED", "(state:ENABLED OR state:STAGED) AND type:SUBORDINATE"},
		{pcaCATypeRoot, "", "type:SELF_SIGNED"},
		{pcaCATypeRoot, "state:ENABLED", "state:ENABLED AND type:SELF_SIGNED"},
	} {
		if got := pcaCAListFilter(tc.caType, tc.filter); got != tc.want {
			t.Errorf("pcaCAListFilter(%q, %q) = %q, want %q", tc.caType, tc.filter, got, tc.want)
		}
	}
}
