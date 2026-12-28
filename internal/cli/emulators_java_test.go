package cli

import (
	"errors"
	"strings"
	"testing"
)

func TestJavaMajorVersion(t *testing.T) {
	for _, tc := range []struct {
		out  string
		want int
		ok   bool
	}{
		{`openjdk version "25.0.1" 2025-10-21`, 25, true},
		{`openjdk version "21" 2023-09-19`, 21, true},
		{`java version "1.8.0_402"`, 8, true},
		{`java version "1.8"`, 0, false},
		{`no version here`, 0, false},
	} {
		got, ok := javaMajorVersion(tc.out)
		if got != tc.want || ok != tc.ok {
			t.Errorf("javaMajorVersion(%q) = %d, %v; want %d, %v", tc.out, got, ok, tc.want, tc.ok)
		}
	}
}

func fakeJava(path, out string, runErr error) javaProbe {
	return javaProbe{
		lookPath: func(string) (string, error) {
			if path == "" {
				return "", errors.New("not found")
			}
			return path, nil
		},
		version: func(string) ([]byte, error) { return []byte(out), runErr },
	}
}

// The errors match gcloud-python 594.0.1's java.RequireJavaInstalled.
func TestRequireJava(t *testing.T) {
	const title = datastoreEmulatorTitle
	for _, tc := range []struct {
		name  string
		probe javaProbe
		want  string
	}{
		{"ok", fakeJava("/usr/bin/java", `openjdk version "25.0.1"`, nil), ""},
		{"missing", fakeJava("", "", nil),
			"To use the Google Cloud Datastore emulator, a Java 25+ JRE must be installed and on your system PATH"},
		{"broken", fakeJava("/usr/bin/java", "", errors.New("exit 1")),
			"Unable to execute the java that was found on your PATH. The Google Cloud Datastore emulator requires a Java 25+ JRE installed and on your system PATH"},
		{"old", fakeJava("/usr/bin/java", `openjdk version "21.0.4"`, nil),
			"The java executable on your PATH is not a Java 25+ JRE. The Google Cloud Datastore emulator requires a Java 25+ JRE installed and on your system PATH"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path, err := tc.probe.requireJava(title, 25)
			if tc.want == "" {
				if err != nil || path != "/usr/bin/java" {
					t.Fatalf("requireJava = %q, %v", path, err)
				}
				return
			}
			if err == nil || err.Error() != tc.want {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

// `emulators datastore start` checks for Java 25 before looking for the
// emulator (gcloud-python 592.0.0).
func TestEmuDatastoreStartRequiresJava25(t *testing.T) {
	grp := newEmulatorsCmds(legacyTestInvocation())
	grp.java = fakeJava("/usr/bin/java", `openjdk version "21.0.4"`, nil)
	err := grp.runEmuDatastoreStart(nil, nil)
	if err == nil || !strings.Contains(err.Error(), "not a Java 25+ JRE") {
		t.Fatalf("err = %v, want Java 25 error", err)
	}
}
