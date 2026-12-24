package cli

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	artifactregistry "google.golang.org/api/artifactregistry/v1"
)

const artifactRegistryExtensionVersion = "2.2.0"

func (s *artifactsCmds) initArtifactsPrintSettings() {
	subs := []*cobra.Command{
		s.artifactsPrintSettingsGradleCmd,
		s.artifactsPrintSettingsMvnCmd,
		s.artifactsPrintSettingsNpmCmd,
		s.artifactsPrintSettingsPythonCmd,
	}
	for _, c := range subs {
		c.Flags().StringVar(&s.flagArtPrintLocation, "location", "", "Location of the repository")
		c.Flags().StringVar(&s.flagArtPrintRepository, "repository", "", "ID of the repository")
		c.Flags().StringVar(&s.flagArtPrintJSONKey, "json-key", "", "Path to service account JSON key")
	}
	s.artifactsPrintSettingsNpmCmd.Flags().StringVar(&s.flagArtPrintNpmScope, "scope", "",
		"Scope to associate with the Artifact Registry registry (must start with '@')")

	for _, c := range subs {
		s.artifactsPrintSettingsCmd.AddCommand(c)
	}
	s.artifactsCmd.AddCommand(s.artifactsPrintSettingsCmd)
}

// printSettingsInputs holds the resolved user inputs for a print-settings run.
type printSettingsInputs struct {
	project    string
	location   string
	repository string
	jsonKey    string
}

func (s *artifactsCmds) resolvePrintSettingsInputs() (*printSettingsInputs, error) {
	project, err := s.inv.project()
	if err != nil {
		return nil, err
	}
	location := s.inv.resolve(s.flagArtPrintLocation, "CLOUDSDK_ARTIFACTS_LOCATION", "")
	if location == "" {
		return nil, fmt.Errorf("Failed to find attribute [location]. " +
			"The attribute can be set in the following ways:\n" +
			"- provide the argument [--location] on the command line\n" +
			"- set the environment variable [CLOUDSDK_ARTIFACTS_LOCATION]")
	}
	repository := s.inv.resolve(s.flagArtPrintRepository, "CLOUDSDK_ARTIFACTS_REPOSITORY", "")
	if repository == "" {
		return nil, fmt.Errorf("Failed to find attribute [repository]. " +
			"The attribute can be set in the following ways:\n" +
			"- provide the argument [--repository] on the command line\n" +
			"- set the environment variable [CLOUDSDK_ARTIFACTS_REPOSITORY]")
	}
	return &printSettingsInputs{
		project:    project,
		location:   location,
		repository: repository,
		jsonKey:    s.flagArtPrintJSONKey,
	}, nil
}

// fetchRepository loads the Repository resource and verifies its format matches
// the expected value (case-insensitive), matching gcloud-python's behaviour.
func (s *artifactsCmds) fetchRepository(ctx context.Context, in *printSettingsInputs, expectFormat string) (*artifactregistry.Repository, error) {
	svc, err := s.inv.clients().ArtifactRegistry(ctx)
	if err != nil {
		return nil, err
	}
	name := fmt.Sprintf("projects/%s/locations/%s/repositories/%s", in.project, in.location, in.repository)
	repo, err := svc.Projects.Locations.Repositories.Get(name).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("fetching repository %s: %w", name, err)
	}
	if !strings.EqualFold(repo.Format, expectFormat) {
		return nil, fmt.Errorf("Invalid repository type %s. Valid type is %s.", repo.Format, expectFormat)
	}
	return repo, nil
}

// getServiceAccountCreds returns base64-encoded service account JSON credentials
// or "" when no service account credentials are available. When jsonKey is set,
// it is read from the given file; otherwise the active account credentials are
// consulted and only returned when they are of type service_account.
func (s *artifactsCmds) getServiceAccountCreds(jsonKey string) (string, error) {
	if jsonKey != "" {
		content, err := os.ReadFile(jsonKey)
		if err != nil {
			return "", fmt.Errorf("reading JSON key file %s: %w", jsonKey, err)
		}
		var parsed any
		if err := json.Unmarshal(content, &parsed); err != nil {
			return "", fmt.Errorf("could not read JSON file %s: %w", jsonKey, err)
		}
		if key, ok := parsed.(map[string]any); ok {
			if u, _ := key["universe_domain"].(string); u != "" && u != artDefaultUniverseDomain {
				return "", errors.New("Service account key files from non-default universe domains are not" +
					" supported for default-universe Artifact Registry endpoints.")
			}
		}
		return base64.StdEncoding.EncodeToString(content), nil
	}

	account := s.inv.flags.account
	if account == "" {
		props, err := s.inv.properties()
		if err == nil {
			account = props.Core.Account
		}
	}
	if account == "" {
		return "", nil
	}
	store, err := s.inv.credentialStore()
	if err != nil {
		return "", nil
	}
	data, err := store.Load(account)
	if err != nil {
		return "", nil
	}
	var probe map[string]any
	if err := json.Unmarshal(data, &probe); err != nil {
		return "", nil
	}
	if probe["type"] != "service_account" {
		return "", nil
	}
	if u, _ := probe["universe_domain"].(string); u != "" && u != artDefaultUniverseDomain {
		return "", errors.New("Service account credentials from non-default universe domains are" +
			" not supported for default-universe Artifact Registry endpoints.")
	}
	tokenHost, _ := s.inv.env.Property("auth", "token_host")
	adc, err := artServiceAccountADC(probe, tokenHost)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(adc), nil
}

// artDefaultTokenURI is the default of gcloud's auth/token_host.
const artDefaultTokenURI = "https://oauth2.googleapis.com/token"

// artServiceAccountADC serializes the stored service account key as
// gcloud-python's creds.ADC(cred).adc does (since 596.0.0, print-settings no
// longer reads legacy_credentials/ACCOUNT/adc.json): only the seven ADC
// fields, the effective token URI (an explicit auth/token_host, else the
// key's own token_uri, else the default) and universe_domain defaulting to
// googleapis.com, as JSON with sorted keys and a two-space indent.
func artServiceAccountADC(key map[string]any, tokenHost string) ([]byte, error) {
	tokenURI := tokenHost
	if tokenURI == "" {
		tokenURI, _ = key["token_uri"].(string)
	}
	if tokenURI == "" {
		tokenURI = artDefaultTokenURI
	}
	universe, _ := key["universe_domain"].(string)
	if universe == "" {
		universe = artDefaultUniverseDomain
	}
	adc := map[string]any{
		"type":            "service_account",
		"client_email":    key["client_email"],
		"private_key_id":  key["private_key_id"],
		"private_key":     key["private_key"],
		"client_id":       key["client_id"],
		"token_uri":       tokenURI,
		"universe_domain": universe,
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(adc); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), nil
}

// artDefaultUniverseDomain is the default of gcloud's core/universe_domain.
// Since 592.0.0 gcloud-python's print-settings rejects service account
// credentials from any other universe (#2141).
const artDefaultUniverseDomain = "googleapis.com"

// --- gradle ---

func (s *artifactsCmds) runArtifactsPrintSettingsGradle(cmd *cobra.Command, args []string) error {
	in, err := s.resolvePrintSettingsInputs()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	repo, err := s.fetchRepository(ctx, in, "MAVEN")
	if err != nil {
		return err
	}
	saCreds, err := s.getServiceAccountCreds(in.jsonKey)
	if err != nil {
		return err
	}
	fmt.Fprint(s.inv.stdout, renderGradleSnippet(in, repo.MavenConfig, saCreds))
	return nil
}

func renderGradleSnippet(in *printSettingsInputs, mavenCfg *artifactregistry.MavenRepositoryConfig, saCreds string) string {
	repoPath := in.project + "/" + in.repository
	tmpl := selectGradleTemplate(mavenCfg, saCreds)
	repl := map[string]string{
		"{location}":          in.location,
		"{repo_path}":         repoPath,
		"{extension_version}": artifactRegistryExtensionVersion,
	}
	if saCreds != "" {
		repl["{username}"] = "_json_key_base64"
		repl["{password}"] = saCreds
	}
	return applyReplacements(tmpl, repl)
}

func selectGradleTemplate(cfg *artifactregistry.MavenRepositoryConfig, saCreds string) string {
	policy := ""
	if cfg != nil {
		policy = cfg.VersionPolicy
	}
	switch {
	case policy == "SNAPSHOT" && saCreds != "":
		return gradleServiceAccountSnapshotTemplate
	case policy == "SNAPSHOT":
		return gradleNoServiceAccountSnapshotTemplate
	case policy == "RELEASE" && saCreds != "":
		return gradleServiceAccountReleaseTemplate
	case policy == "RELEASE":
		return gradleNoServiceAccountReleaseTemplate
	case saCreds != "":
		return gradleServiceAccountTemplate
	default:
		return gradleNoServiceAccountTemplate
	}
}

// --- mvn ---

func (s *artifactsCmds) runArtifactsPrintSettingsMvn(cmd *cobra.Command, args []string) error {
	in, err := s.resolvePrintSettingsInputs()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	repo, err := s.fetchRepository(ctx, in, "MAVEN")
	if err != nil {
		return err
	}
	saCreds, err := s.getServiceAccountCreds(in.jsonKey)
	if err != nil {
		return err
	}
	fmt.Fprint(s.inv.stdout, renderMavenSnippet(in, repo.MavenConfig, saCreds))
	return nil
}

func renderMavenSnippet(in *printSettingsInputs, mavenCfg *artifactregistry.MavenRepositoryConfig, saCreds string) string {
	repoPath := in.project + "/" + in.repository
	tmpl := selectMavenTemplate(mavenCfg, saCreds)
	scheme := "artifactregistry"
	repl := map[string]string{
		"{location}":          in.location,
		"{server_id}":         "artifact-registry",
		"{repo_path}":         repoPath,
		"{extension_version}": artifactRegistryExtensionVersion,
	}
	if saCreds != "" {
		scheme = "https"
		repl["{username}"] = "_json_key_base64"
		repl["{password}"] = saCreds
	}
	repl["{scheme}"] = scheme
	return applyReplacements(tmpl, repl)
}

func selectMavenTemplate(cfg *artifactregistry.MavenRepositoryConfig, saCreds string) string {
	policy := ""
	if cfg != nil {
		policy = cfg.VersionPolicy
	}
	switch {
	case policy == "SNAPSHOT" && saCreds != "":
		return mvnServiceAccountSnapshotTemplate
	case policy == "SNAPSHOT":
		return mvnNoServiceAccountSnapshotTemplate
	case policy == "RELEASE" && saCreds != "":
		return mvnServiceAccountReleaseTemplate
	case policy == "RELEASE":
		return mvnNoServiceAccountReleaseTemplate
	case saCreds != "":
		return mvnServiceAccountTemplate
	default:
		return mvnNoServiceAccountTemplate
	}
}

// --- npm ---

func (s *artifactsCmds) runArtifactsPrintSettingsNpm(cmd *cobra.Command, args []string) error {
	in, err := s.resolvePrintSettingsInputs()
	if err != nil {
		return err
	}
	scope := s.flagArtPrintNpmScope
	if scope != "" && (!strings.HasPrefix(scope, "@") || len(scope) <= 1) {
		return fmt.Errorf(`Scope name must start with "@" and be longer than 1 character.`)
	}
	ctx := cmd.Context()
	if _, err := s.fetchRepository(ctx, in, "NPM"); err != nil {
		return err
	}
	saCreds, err := s.getServiceAccountCreds(in.jsonKey)
	if err != nil {
		return err
	}
	fmt.Fprint(s.inv.stdout, renderNpmSnippet(in, scope, saCreds))
	return nil
}

func renderNpmSnippet(in *printSettingsInputs, scope, saCreds string) string {
	repoPath := in.project + "/" + in.repository
	registryPath := fmt.Sprintf("%s-npm.pkg.dev/%s/", in.location, repoPath)
	configuredRegistry := "registry"
	if scope != "" {
		configuredRegistry = scope + ":" + configuredRegistry
	}
	tmpl := npmNoServiceAccountTemplate
	repl := map[string]string{
		"{configured_registry}": configuredRegistry,
		"{registry_path}":       registryPath,
		"{repo_path}":           repoPath,
	}
	if saCreds != "" {
		tmpl = npmServiceAccountTemplate
		repl["{password}"] = saCreds
	}
	return applyReplacements(tmpl, repl)
}

// --- python ---

func (s *artifactsCmds) runArtifactsPrintSettingsPython(cmd *cobra.Command, args []string) error {
	in, err := s.resolvePrintSettingsInputs()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	if _, err := s.fetchRepository(ctx, in, "PYTHON"); err != nil {
		return err
	}
	saCreds, err := s.getServiceAccountCreds(in.jsonKey)
	if err != nil {
		return err
	}
	fmt.Fprint(s.inv.stdout, renderPythonSnippet(in, saCreds))
	return nil
}

func renderPythonSnippet(in *printSettingsInputs, saCreds string) string {
	repoPath := in.project + "/" + in.repository
	tmpl := pythonNoServiceAccountTemplate
	repl := map[string]string{
		"{location}":  in.location,
		"{repo_path}": repoPath,
		"{repo}":      in.repository,
	}
	if saCreds != "" {
		tmpl = pythonServiceAccountTemplate
		repl["{password}"] = saCreds
	}
	return applyReplacements(tmpl, repl)
}

// applyReplacements performs literal substitution of {key} tokens in tmpl
// using values from repl. Only tokens whose body matches [A-Za-z_][A-Za-z0-9_]*
// are considered; other "{...}" sequences (for example Groovy/Gradle blocks)
// are left untouched. Substitution is done in a single pass so that
// replacement values that themselves contain "{...}" (e.g. base64-encoded
// JSON keys) are not re-expanded.
func applyReplacements(tmpl string, repl map[string]string) string {
	var b strings.Builder
	b.Grow(len(tmpl))
	i := 0
	for i < len(tmpl) {
		if tmpl[i] != '{' {
			b.WriteByte(tmpl[i])
			i++
			continue
		}
		// Scan a candidate identifier body.
		j := i + 1
		for j < len(tmpl) && isTokenByte(tmpl[j]) {
			j++
		}
		if j > i+1 && j < len(tmpl) && tmpl[j] == '}' {
			token := tmpl[i : j+1]
			if val, ok := repl[token]; ok {
				b.WriteString(val)
			} else {
				b.WriteString(token)
			}
			i = j + 1
			continue
		}
		// Not a substitutable token — emit the `{` verbatim and keep scanning.
		b.WriteByte('{')
		i++
	}
	return b.String()
}

func isTokenByte(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z':
		return true
	case c >= 'A' && c <= 'Z':
		return true
	case c >= '0' && c <= '9':
		return true
	case c == '_':
		return true
	}
	return false
}
