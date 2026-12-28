package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Property returns the value of section/key from the CLOUDSDK_<SECTION>_<KEY>
// environment variable, falling back to the active configuration file. It
// reaches properties that Properties doesn't model, such as
// workflows/location, and returns "" when the property is unset.
func (e Env) Property(section, key string) (string, error) {
	if v := e.Getenv(propertyEnvVar(section, key)); v != "" {
		return v, nil
	}
	path, err := e.activeConfigPath()
	if err != nil {
		return "", err
	}
	f, err := readINIFile(path)
	if err != nil {
		return "", err
	}
	return f.get(section, key), nil
}

// SetProperty sets section/key in the active configuration file, leaving
// every other property in the file untouched.
func (e Env) SetProperty(section, key, value string) error {
	return e.editActiveConfig(section, key, func(f *iniFile) { f.set(section, key, value) })
}

// UnsetProperty removes section/key from the active configuration file,
// leaving every other property in the file untouched.
func (e Env) UnsetProperty(section, key string) error {
	return e.editActiveConfig(section, key, func(f *iniFile) { f.unset(section, key) })
}

// FileProperties returns every property set in the active configuration
// file, keyed by section and then key.
func (e Env) FileProperties() (map[string]map[string]string, error) {
	path, err := e.activeConfigPath()
	if err != nil {
		return nil, err
	}
	f, err := readINIFile(path)
	if err != nil {
		return nil, err
	}
	props := map[string]map[string]string{}
	f.each(func(section, key, val string) {
		if section == "" {
			return
		}
		if props[section] == nil {
			props[section] = map[string]string{}
		}
		props[section][key] = val
	})
	return props, nil
}

// propertyNameRE matches gcloud section and property names, e.g. core,
// quota_project, api_endpoint_overrides.
var propertyNameRE = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

// ValidatePropertyName reports whether section/key is a well-formed property
// name. Unlike Python gcloud it doesn't check the name against a schema of
// known properties, so properties gcloud-go doesn't model can still be set.
func ValidatePropertyName(section, key string) error {
	if !propertyNameRE.MatchString(section) {
		return fmt.Errorf("invalid section name [%s]", section)
	}
	if !propertyNameRE.MatchString(key) {
		return fmt.Errorf("invalid property name [%s] in section [%s]", key, section)
	}
	return nil
}

// propertyChoices returns the values gcloud-python accepts for section/key,
// or nil when gcloud-go doesn't restrict them.
func propertyChoices(section, key string) []string {
	if section == "core" && (key == "format" || key == "default_format") {
		// core/format and core/default_format choices (gcloud-python 594.0.0).
		return []string{"config", "default", "disable", "flattened", "json", "list", "none", "object", "text"}
	}
	return nil
}

// ValidatePropertyValue returns gcloud-python's error when value is not one
// of the choices of section/key. Properties without choices accept any value.
func ValidatePropertyValue(section, key, value string) error {
	choices := propertyChoices(section, key)
	if choices == nil || slices.Contains(choices, value) {
		return nil
	}
	quoted := make([]string, len(choices))
	for i, c := range choices {
		quoted[i] = "'" + c + "'"
	}
	return fmt.Errorf("Invalid value for property [%s/%s]: [%s] is not one of [%s].",
		section, key, value, strings.Join(quoted, ", "))
}

// editActiveConfig validates section/key, applies edit to the active
// configuration file and writes it back.
func (e Env) editActiveConfig(section, key string, edit func(*iniFile)) error {
	if err := ValidatePropertyName(section, key); err != nil {
		return err
	}
	path, err := e.activeConfigPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("creating configurations directory: %w", err)
	}
	f, err := readINIFile(path)
	if err != nil {
		return err
	}
	edit(f)
	return f.write(path)
}

// activeConfigPath returns the path of the active configuration file.
func (e Env) activeConfigPath() (string, error) {
	dir, err := e.ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "configurations", "config_"+e.ActiveConfigName()), nil
}

// propertyEnvVar returns the environment variable gcloud reads for
// section/key, e.g. CLOUDSDK_WORKFLOWS_LOCATION for workflows/location.
func propertyEnvVar(section, key string) string {
	return "CLOUDSDK_" + strings.ToUpper(section) + "_" + strings.ToUpper(key)
}
