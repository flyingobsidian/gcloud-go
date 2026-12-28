package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProperty(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLOUDSDK_CONFIG", dir)
	t.Setenv("CLOUDSDK_ACTIVE_CONFIG_NAME", "default")
	if err := os.MkdirAll(filepath.Join(dir, "configurations"), 0o700); err != nil {
		t.Fatal(err)
	}
	ini := "[core]\nproject = p\n\n[workflows]\n# comment\nlocation = europe-west2\n"
	if err := os.WriteFile(filepath.Join(dir, "configurations", "config_default"), []byte(ini), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		section string
		key     string
		env     string
		want    string
	}{
		{"from config", "workflows", "location", "", "europe-west2"},
		{"env wins over config", "workflows", "location", "us-east1", "us-east1"},
		{"unset key", "workflows", "other", "", ""},
		{"unset section", "scheduler", "location", "", ""},
		{"same key in other section", "core", "location", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(propertyEnvVar(tt.section, tt.key), tt.env)
			got, err := OSEnv().Property(tt.section, tt.key)
			if err != nil {
				t.Fatalf("Property() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Property(%q, %q) = %q, want %q", tt.section, tt.key, got, tt.want)
			}
		})
	}
}

func TestPropertyMissingConfig(t *testing.T) {
	t.Setenv("CLOUDSDK_CONFIG", t.TempDir())
	t.Setenv("CLOUDSDK_ACTIVE_CONFIG_NAME", "default")
	got, err := OSEnv().Property("workflows", "location")
	if err != nil || got != "" {
		t.Errorf("Property() = %q, %v; want \"\", nil", got, err)
	}
}

func TestValidatePropertyValue(t *testing.T) {
	const choices = "['config', 'default', 'disable', 'flattened', 'json', 'list', 'none', 'object', 'text']"
	for _, tc := range []struct {
		section, key, value, wantErr string
	}{
		{"core", "format", "json", ""},
		{"core", "default_format", "none", ""},
		{"core", "format", "yaml", "Invalid value for property [core/format]: [yaml] is not one of " + choices + "."},
		{"core", "format", "json(name)", "Invalid value for property [core/format]: [json(name)] is not one of " + choices + "."},
		{"core", "default_format", "JSON", "Invalid value for property [core/default_format]: [JSON] is not one of " + choices + "."},
		{"core", "project", "anything", ""},
		{"compute", "format", "anything", ""},
	} {
		err := ValidatePropertyValue(tc.section, tc.key, tc.value)
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != tc.wantErr {
			t.Errorf("ValidatePropertyValue(%s/%s, %q) = %q, want %q", tc.section, tc.key, tc.value, got, tc.wantErr)
		}
	}
}
