package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func xferTestCmds(dirs []string, logs string) *transferCmds {
	s := newTransferCmds(legacyTestInvocation())
	s.flagXferPool = "pool"
	s.flagXferMemlockLimit = 1000000000
	s.flagXferMountDirs = dirs
	s.flagXferLogsDirectory = logs
	return s
}

func TestXferAgentDockerCmdEntireFilesystem(t *testing.T) {
	for _, tc := range []struct {
		set  bool
		dirs []string
	}{{false, nil}, {true, []string{"/data", "/"}}} {
		c, err := xferTestCmds(tc.dirs, "/tmp").xferBuildAgentDockerCmd(tc.set, "p", "", "/tmp", 0)
		if err != nil {
			t.Fatal(err)
		}
		got := strings.Join(c, " ")
		if !strings.Contains(got, " -v=/:/transfer_root ") || !strings.HasSuffix(got, " --enable-mount-directory") {
			t.Errorf("dirs %v: command = %q", tc.dirs, got)
		}
	}
}

func TestXferAgentDockerCmdRestrictedMounts(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(root, "data")
	logs := filepath.Join(root, "logs")
	creds := filepath.Join(root, "creds", "key.json")
	for _, d := range []string{data, logs, filepath.Dir(creds)} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(creds, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	c, err := xferTestCmds([]string{"data", data + "/sub/../"}, logs).xferBuildAgentDockerCmd(true, "p", creds, logs, 0)
	if err != nil {
		t.Fatal(err)
	}
	var mounts []string
	for _, a := range c {
		if strings.HasPrefix(a, "-v=") {
			mounts = append(mounts, a)
		}
	}
	want := []string{
		"-v=" + creds + ":/transfer_root" + creds + ":ro",
		"-v=" + data + ":/transfer_root" + data,
		"-v=" + logs + ":/transfer_root" + logs,
	}
	if !reflect.DeepEqual(mounts, want) {
		t.Errorf("mounts = %v\nwant     %v", mounts, want)
	}
	if got := strings.Join(c, " "); !strings.Contains(got, " --log-dir="+logs+" ") || !strings.HasSuffix(got, " --enable-mount-directory") {
		t.Errorf("command = %q", got)
	}
}

func TestXferAgentDockerCmdRejectsUnmountablePaths(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/", filepath.Join(root, "toroot")); err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(root, "data")
	if err := os.MkdirAll(data, 0700); err != nil {
		t.Fatal(err)
	}
	creds := filepath.Join(data, "key.json")
	if err := os.WriteFile(creds, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "linkdir")
	if err := os.Symlink(data, link); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		dirs  []string
		creds string
		want  string
	}{
		{[]string{}, "", "Invalid value for [--mount-directories]: Cannot mount the path [] to the agent container: The path is empty."},
		{[]string{"/a:b"}, "", "Invalid value for [--mount-directories]: Cannot mount the path [/a:b] to the agent container: " +
			"The path contains a colon (:), which the container manager uses as a separator in volume flags."},
		{[]string{filepath.Join(root, "toroot")}, "", "Invalid value for [--mount-directories]: Cannot mount the path [" +
			filepath.Join(root, "toroot") + "] to the agent container: The path resolves to the root of the filesystem. " +
			`To mount the entire filesystem, specify exactly "/" in --mount-directories or omit --mount-directories.`},
		{[]string{link}, creds, "Invalid value for [--creds-file]: Cannot mount the credentials file [" + creds +
			"] read-only: The mounted path [" + link + "] contains the same file as [" + filepath.Join(link, "key.json") +
			"]. Move the credentials file outside the mounted directories and the logs directory, or specify --creds-file=" +
			filepath.Join(link, "key.json") + "."},
		{[]string{data}, filepath.Join(link, "key.json"), "Invalid value for [--creds-file]: Cannot mount the credentials file [" +
			filepath.Join(link, "key.json") + "] read-only: The mounted path [" + data + "] contains the same file as [" + creds +
			"]. Move the credentials file outside the mounted directories and the logs directory, or specify --creds-file=" + creds + "."},
	} {
		_, err := xferTestCmds(tc.dirs, "/tmp").xferBuildAgentDockerCmd(true, "p", tc.creds, "/tmp", 0)
		if err == nil || err.Error() != tc.want {
			t.Errorf("dirs %v creds %q:\nerr  = %v\nwant = %s", tc.dirs, tc.creds, err, tc.want)
		}
	}
}
