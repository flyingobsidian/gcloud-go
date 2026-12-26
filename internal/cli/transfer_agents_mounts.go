package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

// --- transfer agents install --mount-directories (#2380) ---
//
// gcloud-python 596.0.0 mounts each requested host path, the logs directory
// and the credentials file (read-only) at the same path below
// /transfer_root in the agent container, always passes
// --enable-mount-directory, and rejects paths it cannot mount safely
// (surface/transfer/agents/install.py).

// xferContainerMountRoot is the container directory below which host paths
// are mounted.
const xferContainerMountRoot = "/transfer_root"

func xferUnmountable(flag, path, reason string) error {
	return verbatimErrorf("Invalid value for [%s]: Cannot mount the path [%s] to the agent container: %s", flag, path, reason)
}

// xferExpandPath is Python's os.path.abspath(os.path.expanduser(path)).
func xferExpandPath(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			path = home + path[1:]
		}
	}
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return path
}

// xferStrerror returns the C strerror text for an errno, as Python's
// OSError.strerror shows it ("Permission denied").
func xferStrerror(err error) string {
	var errno syscall.Errno
	msg := err.Error()
	if errors.As(err, &errno) {
		msg = errno.Error()
	}
	if msg == "" {
		return msg
	}
	return strings.ToUpper(msg[:1]) + msg[1:]
}

// xferResolvePath is _resolve_path: it resolves symbolic links in path. For
// a path that doesn't exist it resolves the longest existing prefix, like
// os.path.realpath(strict=False).
func xferResolvePath(flag, path, display string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err == nil {
		return resolved, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", xferUnmountable(flag, display, fmt.Sprintf("Could not resolve symbolic links in the path: %s.", xferStrerror(err)))
	}
	dir, rest := path, ""
	for dir != "/" {
		rest = filepath.Join(filepath.Base(dir), rest)
		dir = filepath.Dir(dir)
		resolved, err := filepath.EvalSymlinks(dir)
		if err == nil {
			return filepath.Join(resolved, rest), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", xferUnmountable(flag, display, fmt.Sprintf("Could not resolve symbolic links in the path: %s.", xferStrerror(err)))
		}
	}
	return path, nil
}

// xferMountablePath is _get_mountable_path.
func xferMountablePath(flag, path string) (string, error) {
	if path == "" {
		return "", xferUnmountable(flag, path, "The path is empty.")
	}
	expanded := xferExpandPath(path)
	if !strings.HasPrefix(expanded, "/") {
		return "", xferUnmountable(flag, path, "The path does not resolve to an absolute POSIX path.")
	}
	expanded = "/" + strings.TrimLeft(expanded, "/")
	if strings.Contains(expanded, ":") {
		return "", xferUnmountable(flag, path,
			"The path contains a colon (:), which the container manager uses as a separator in volume flags.")
	}
	root := expanded == "/"
	if !root {
		resolved, err := xferResolvePath(flag, expanded, path)
		if err != nil {
			return "", err
		}
		root = resolved == "/"
	}
	if root {
		return "", xferUnmountable(flag, path,
			`The path resolves to the root of the filesystem. To mount the entire filesystem, specify exactly "/" in --mount-directories or omit --mount-directories.`)
	}
	return expanded, nil
}

// xferCheckCredsReadOnly is _check_creds_file_is_read_only_in_all_mounts.
func xferCheckCredsReadOnly(flag, creds string, writable []string) error {
	resolvedCreds, err := xferResolvePath(flag, creds, creds)
	if err != nil {
		return err
	}
	for _, mount := range writable {
		resolvedMount, err := xferResolvePath(flag, mount, mount)
		if err != nil {
			return err
		}
		if resolvedCreds == resolvedMount || strings.HasPrefix(resolvedCreds, resolvedMount+"/") {
			rel, _ := filepath.Rel(resolvedMount, resolvedCreds)
			inMount := filepath.Join(mount, rel)
			if inMount != creds {
				return verbatimErrorf("Invalid value for [%s]: Cannot mount the credentials file [%s] read-only: The mounted path [%s] "+
					"contains the same file as [%s]. Move the credentials file outside the mounted directories and the logs directory, "+
					"or specify --creds-file=%s.", flag, creds, mount, inMount, inMount)
			}
		}
		if strings.HasPrefix(creds, mount+"/") {
			rel, _ := filepath.Rel(mount, creds)
			if expected := filepath.Join(resolvedMount, rel); resolvedCreds != expected {
				return verbatimErrorf("Invalid value for [%s]: Cannot mount the credentials file [%s] read-only: The path is inside "+
					"the mounted path [%s] through a symbolic link that resolves to [%s]. Move the credentials file outside the mounted "+
					"directories and the logs directory, or specify --creds-file=%s.", flag, creds, mount, resolvedCreds, resolvedCreds)
			}
		}
	}
	return nil
}

// xferRestrictedMounts returns the volume flags for --mount-directories
// dirs: each directory, the logs directory and the credentials file (if
// any, read-only) at the same path below /transfer_root, parents first.
func xferRestrictedMounts(dirs []string, logsDir, creds string) ([]string, error) {
	if len(dirs) == 0 {
		return nil, xferUnmountable("--mount-directories", "", "The path is empty.")
	}
	logs, err := xferMountablePath("--logs-directory", logsDir)
	if err != nil {
		return nil, err
	}
	readOnly := map[string]bool{}
	var mounts []string
	for _, d := range dirs {
		p, err := xferMountablePath("--mount-directories", d)
		if err != nil {
			return nil, err
		}
		mounts = append(mounts, p)
		readOnly[p] = false
	}
	readOnly[logs] = false
	if creds != "" {
		c, err := xferMountablePath("--creds-file", creds)
		if err != nil {
			return nil, err
		}
		if err := xferCheckCredsReadOnly("--creds-file", c, append(mounts, logs)); err != nil {
			return nil, err
		}
		readOnly[c] = true
	}
	paths := make([]string, 0, len(readOnly))
	for p := range readOnly {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	flags := make([]string, 0, len(paths))
	for _, p := range paths {
		f := "-v=" + p + ":" + xferContainerMountRoot + p
		if readOnly[p] {
			f += ":ro"
		}
		flags = append(flags, f)
	}
	return flags, nil
}
