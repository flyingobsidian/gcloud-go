package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runCredConfigForTest runs workload-identity-pools create-cred-config with
// set applied to fresh flags and returns the credential and certificate
// config files it wrote.
func runCredConfigForTest(t *testing.T, set func(*iamCmds)) (cred, cert map[string]any, err error) {
	t.Helper()
	inv, _, _ := newTestInvocation(t, nil, "")
	grp := newIamCmds(inv)
	dir := t.TempDir()
	grp.flagOutputFile = filepath.Join(dir, "cred.json")
	grp.flagCredCertConfigOutput = filepath.Join(dir, "cert_config.json")
	set(grp)
	if err = grp.runCreateCredConfig(nil, []string{"//iam.googleapis.com/projects/1/locations/global/workloadIdentityPools/p/providers/pr"}); err != nil {
		return nil, nil, err
	}
	read := func(p string) map[string]any {
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		return m
	}
	return read(grp.flagOutputFile), read(grp.flagCredCertConfigOutput), nil
}

func TestCreateCredConfigActorToken(t *testing.T) {
	cred, _, err := runCredConfigForTest(t, func(g *iamCmds) {
		g.flagCredentialSourceFile = "/tokens.json"
		g.flagCredentialSourceFieldName = "subject"
		g.flagCredActorTokenFieldName = "actor"
	})
	if err != nil {
		t.Fatal(err)
	}
	src, _ := json.Marshal(cred["credential_source"])
	if want := `{"file":"/tokens.json","format":{"actor_token_field_name":"actor","subject_token_field_name":"subject","type":"json"}}`; string(src) != want {
		t.Errorf("credential_source = %s, want %s", src, want)
	}
	if cred["actor_token_type"] != "urn:ietf:params:oauth:token-type:jwt" {
		t.Errorf("actor_token_type = %v", cred["actor_token_type"])
	}
}

func TestCreateCredConfigFileAndCertificate(t *testing.T) {
	cred, cert, err := runCredConfigForTest(t, func(g *iamCmds) {
		g.flagCredentialSourceFile = "/tokens.json"
		g.flagCredentialSourceFieldName = "subject"
		g.flagCredActorTokenFieldName = "actor"
		g.flagCredActorTokenType = "urn:example:actor"
		g.flagCredCertPath = "/cert.pem"
		g.flagCredCertKeyPath = "/key.pem"
		g.flagCredCertTrustChainPath = "/chain.pem"
	})
	if err != nil {
		t.Fatal(err)
	}
	src := cred["credential_source"].(map[string]any)
	c, _ := json.Marshal(src["certificate"])
	if !strings.Contains(string(c), `"certificate_config_location":"`) || !strings.Contains(string(c), `"trust_chain_path":"/chain.pem"`) {
		t.Errorf("certificate = %s", c)
	}
	if cred["subject_token_type"] != "urn:ietf:params:oauth:token-type:jwt" || cred["actor_token_type"] != "urn:example:actor" ||
		!strings.Contains(cred["token_url"].(string), "sts.mtls.googleapis.com") {
		t.Errorf("cred = %v", cred)
	}
	cc, _ := json.Marshal(cert)
	if want := `{"cert_configs":{"workload":{"cert_path":"/cert.pem","key_path":"/key.pem"}}}`; string(cc) != want {
		t.Errorf("certificate config = %s, want %s", cc, want)
	}
}

func TestCreateCredConfigCertificateOnly(t *testing.T) {
	cred, cert, err := runCredConfigForTest(t, func(g *iamCmds) {
		g.flagCredCertPath = "/cert.pem"
		g.flagCredCertKeyPath = "/key.pem"
	})
	if err != nil {
		t.Fatal(err)
	}
	src, _ := json.Marshal(cred["credential_source"])
	if !strings.HasPrefix(string(src), `{"certificate":{"certificate_config_location":`) || cred["subject_token_type"] != "urn:ietf:params:oauth:token-type:mtls" {
		t.Errorf("cred = %v", cred)
	}
	if cert == nil {
		t.Error("certificate config not written")
	}
}

func TestCreateCredConfigActorTokenErrors(t *testing.T) {
	for _, tc := range []struct {
		set  func(*iamCmds)
		want string
	}{
		{func(g *iamCmds) { g.flagCredentialSourceFile = "/f"; g.flagCredActorTokenType = "x" },
			"--actor-token-field-name must be specified when --actor-token-type is provided."},
		{func(g *iamCmds) { g.flagCredentialSourceURL = "http://x"; g.flagCredActorTokenFieldName = "a" },
			"--actor-token-field-name can only be used with --credential-source-file."},
		{func(g *iamCmds) {
			g.flagCredentialSourceFile, g.flagCredentialSourceType, g.flagCredActorTokenFieldName = "/f", "text", "a"
		}, `--actor-token-field-name can only be used when --credential-source-type is "json".`},
		{func(g *iamCmds) { g.flagCredentialSourceFile, g.flagCredActorTokenFieldName = "/f", "a" },
			"--actor-token-field-name requires --credential-source-field-name."},
		{func(g *iamCmds) {
			g.flagCredentialSourceFile, g.flagCredentialSourceFieldName, g.flagCredActorTokenFieldName = "/f", "t", "t"
		}, "--actor-token-field-name cannot be the same as --credential-source-field-name"},
		{func(g *iamCmds) { g.flagCredentialSourceFile, g.flagCredCertPath = "/f", "/cert.pem" },
			"--credential-cert-private-key-path must be specified if --credential-cert-path is provided."},
		{func(g *iamCmds) { g.flagCredentialSourceFile, g.flagCredCertKeyPath = "/f", "/key.pem" },
			"--credential-cert-private-key-path can be used only when --credential-cert-path is specified"},
	} {
		if _, _, err := runCredConfigForTest(t, tc.set); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("err = %v, want %q", err, tc.want)
		}
	}
}
