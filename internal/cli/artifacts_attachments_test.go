package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestArtAttachmentLocalName(t *testing.T) {
	const base = "projects/p/locations/l/repositories/r/files/"
	for _, tc := range []struct {
		file        string
		annotations map[string]string
		want        string
	}{
		{base + "sha256:123", nil, "123"},
		{base + "sha256:pkg%2Fv1.0", nil, "pkg/v1.0"},
		{base + "plain", nil, "plain"},
		{base + "sha256:123", map[string]string{artAttachmentFileNameAnnotation: "sbom.json"}, "sbom.json"},
		{base + "sha256:123", map[string]string{artAttachmentFileNameAnnotation: "../evil"}, "../evil"},
	} {
		if got := artAttachmentLocalName(tc.file, tc.annotations); got != tc.want {
			t.Errorf("artAttachmentLocalName(%q, %v) = %q, want %q", tc.file, tc.annotations, got, tc.want)
		}
	}
}

func TestArtAttachmentDestPath(t *testing.T) {
	dest := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(filepath.Join(outside, "target"), filepath.Join(dest, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "existing"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "existing"), filepath.Join(dest, "link2")); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"sbom.json", "123", ".hidden", "a..b"} {
		got, err := artAttachmentDestPath(dest, name)
		if err != nil || got != filepath.Join(dest, name) {
			t.Errorf("artAttachmentDestPath(%q) = %q, %v; want %q", name, got, err, filepath.Join(dest, name))
		}
	}
	for _, name := range []string{
		"", "   ", ".", "..", "../evil", "a/b", `a\b`, "a\x00b", "C:evil", "c:", `\\server\share`, "link", "link2",
	} {
		if got, err := artAttachmentDestPath(dest, name); err == nil {
			t.Errorf("artAttachmentDestPath(%q) = %q, want error", name, got)
		} else if want := "Invalid attachment file name: " + name; err.Error() != want {
			t.Errorf("artAttachmentDestPath(%q) error = %q, want %q", name, err, want)
		}
	}
}
