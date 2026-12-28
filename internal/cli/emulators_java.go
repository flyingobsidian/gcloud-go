package cli

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
)

// --- Java version check for the Java-based emulators (#2132) ---
//
// gcloud-python's command_lib/util/java.RequireJavaInstalled: find `java` on
// PATH, run `java -Dfile.encoding=UTF-8 -version` and require a minimum
// major version. Since 592.0.0 `emulators datastore start` requires Java 25.

// datastoreEmulatorTitle is gcloud-python's datastore_util.DATASTORE_TITLE.
const datastoreEmulatorTitle = "Google Cloud Datastore emulator"

// javaMajorVersion parses the major version from `java -version` output,
// handling both the legacy "1.8.0_x" scheme and JEP 223 versions ("25.0.1").
func javaMajorVersion(output string) (int, bool) {
	if regexp.MustCompile(`version "1\.`).MatchString(output) {
		m := regexp.MustCompile(`version "(\d+)\.(\d+)\.`).FindStringSubmatch(output)
		if m == nil {
			return 0, false
		}
		v, err := strconv.Atoi(m[2])
		return v, err == nil
	}
	m := regexp.MustCompile(`version "([1-9][0-9]*)`).FindStringSubmatch(output)
	if m == nil {
		return 0, false
	}
	v, err := strconv.Atoi(m[1])
	return v, err == nil
}

// javaProbe locates and runs java; tests replace it.
type javaProbe struct {
	lookPath func(string) (string, error)
	version  func(path string) ([]byte, error)
}

func defaultJavaProbe() javaProbe {
	return javaProbe{
		lookPath: exec.LookPath,
		version: func(path string) ([]byte, error) {
			return exec.Command(path, "-Dfile.encoding=UTF-8", "-version").CombinedOutput()
		},
	}
}

// requireJava returns the path of a Java minVersion+ JRE on PATH, or
// gcloud-python's error for forText.
func (p javaProbe) requireJava(forText string, minVersion int) (string, error) {
	path, err := p.lookPath("java")
	if err != nil || path == "" {
		return "", fmt.Errorf("To use the %s, a Java %d+ JRE must be installed and on your system PATH", forText, minVersion)
	}
	out, err := p.version(path)
	if err != nil {
		return "", fmt.Errorf("Unable to execute the java that was found on your PATH. The %s requires a Java %d+ JRE installed and on your system PATH", forText, minVersion)
	}
	if v, ok := javaMajorVersion(string(out)); !ok || v < minVersion {
		return "", fmt.Errorf("The java executable on your PATH is not a Java %d+ JRE. The %s requires a Java %d+ JRE installed and on your system PATH", minVersion, forText, minVersion)
	}
	return path, nil
}
