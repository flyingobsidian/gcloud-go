package cli

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
)

// --- Compute Engine resource-argument resolution for describe commands ---
//
// A port of the parts of gcloud's compute ResourceArgument
// (command_lib/compute/flags.py) that describe commands use: a resource is
// named by NAME plus a scope flag, or by a full or relative resource URL, and
// when neither gives the scope it comes from the compute/zone and
// compute/region properties.

// computeScopeKind is a Compute Engine resource scope.
type computeScopeKind int

const (
	computeScopeGlobal computeScopeKind = iota
	computeScopeRegion
	computeScopeZone
)

// flag is the scope's flag, as named in gcloud's errors.
func (k computeScopeKind) flag() string {
	switch k {
	case computeScopeZone:
		return "--zone"
	case computeScopeRegion:
		return "--region"
	}
	return "--global"
}

// computeResourceArg describes the positional resource argument of one
// describe command.
type computeResourceArg struct {
	// collection is the API collection in resource URLs, e.g. "disks".
	collection string
	// scopes the resource exists in, in gcloud's resolution order.
	scopes []computeScopeKind
	// defaultScope is used when no flag or URL gives the scope and there is
	// more than one; nil means try each scope's property in turn.
	defaultScope *computeScopeKind
}

// computeRef is a resolved Compute Engine resource reference.
type computeRef struct {
	project  string
	scope    computeScopeKind
	location string // zone or region name; empty for global resources
	name     string
}

// computeResourceURL matches full and relative Compute Engine resource URLs:
// .../projects/P/(global|regions/R|zones/Z)/COLLECTION/NAME.
var computeResourceURL = regexp.MustCompile(`(?:^|/)projects/([^/]+)/(?:global|(regions|zones)/([^/]+))/([^/]+)/([^/]+)$`)

// computeScopeFlags are the scope flag values of one invocation; empty
// strings are unset flags.
type computeScopeFlags struct {
	zone, region string
}

// resolveComputeRef resolves arg against a's scopes, following gcloud's
// ResolveAsResource: a resource URL gives everything; otherwise a scope flag
// wins, then a single scope or the default scope, then the compute/zone and
// compute/region properties in scope order.
func (s *computeCmds) resolveComputeRef(arg string, a computeResourceArg, flags computeScopeFlags) (computeRef, error) {
	if flags.zone != "" && flags.region != "" && a.has(computeScopeZone) && a.has(computeScopeRegion) {
		return computeRef{}, fmt.Errorf("argument --region: At most one of --region | --zone can be specified.")
	}
	if strings.Contains(arg, "/") {
		return a.parseURL(arg)
	}
	project, err := s.inv.project()
	if err != nil {
		return computeRef{}, err
	}
	ref := computeRef{project: project, name: arg}

	switch {
	case flags.zone != "" && a.has(computeScopeZone):
		ref.scope, ref.location = computeScopeZone, path.Base(flags.zone)
		return ref, nil
	case flags.region != "" && a.has(computeScopeRegion):
		ref.scope, ref.location = computeScopeRegion, path.Base(flags.region)
		return ref, nil
	}

	candidates := a.scopes
	if len(a.scopes) > 1 && a.defaultScope != nil {
		candidates = []computeScopeKind{*a.defaultScope}
	}
	for _, scope := range candidates {
		location, err := s.scopeProperty(scope)
		if err != nil {
			return computeRef{}, err
		}
		if scope == computeScopeGlobal {
			ref.scope = scope
			return ref, nil
		}
		if location != "" {
			ref.scope, ref.location = scope, path.Base(location)
			return ref, nil
		}
	}
	return computeRef{}, a.underspecified(arg)
}

// has reports whether the resource exists in scope.
func (a computeResourceArg) has(scope computeScopeKind) bool {
	for _, s := range a.scopes {
		if s == scope {
			return true
		}
	}
	return false
}

// underspecified is gcloud's UnderSpecifiedResourceError for name.
func (a computeResourceArg) underspecified(name string) error {
	var flags []string
	for _, s := range a.scopes {
		flags = append(flags, s.flag())
	}
	sort.Strings(flags)
	if len(flags) > 1 {
		return fmt.Errorf("Underspecified resource [%s]. Specify one of the [%s] flags.", name, strings.Join(flags, ", "))
	}
	return fmt.Errorf("Underspecified resource [%s]. Specify the [%s] flag.", name, strings.Join(flags, ", "))
}

// parseURL resolves a full or relative resource URL of a's collection.
func (a computeResourceArg) parseURL(u string) (computeRef, error) {
	m := computeResourceURL.FindStringSubmatch(u)
	if m == nil || m[4] != a.collection {
		return computeRef{}, fmt.Errorf("invalid resource %q: expected a name or %s URL", u, a.collection)
	}
	ref := computeRef{project: m[1], scope: computeScopeGlobal, location: m[3], name: m[5]}
	switch m[2] {
	case "zones":
		ref.scope = computeScopeZone
	case "regions":
		ref.scope = computeScopeRegion
	}
	if !a.has(ref.scope) {
		return computeRef{}, fmt.Errorf("invalid resource %q: expected a name or %s URL", u, a.collection)
	}
	return ref, nil
}

// scopeProperty returns the compute/zone or compute/region property for
// scope, honoring the environment; it is empty for the global scope.
func (s *computeCmds) scopeProperty(scope computeScopeKind) (string, error) {
	if scope == computeScopeGlobal {
		return "", nil
	}
	props, err := s.inv.properties()
	if err != nil {
		return "", err
	}
	if scope == computeScopeZone {
		return s.inv.resolve("", "CLOUDSDK_COMPUTE_ZONE", props.Compute.Zone), nil
	}
	return s.inv.resolve("", "CLOUDSDK_COMPUTE_REGION", props.Compute.Region), nil
}
