// Package selfupdate implements updates from the ARTEX UI. It downloads, verifies,
// and stages GitHub release binaries, then replaces the executable on next startup.
//
// The startup scripts supervise process exit codes. This package handles download,
// SHA256 verification, smoke testing, replacement, and rollback on both platforms.
// Keeping verification in Go avoids separate shell and batch implementations.
// A bad executable cannot run rollback logic and would be restarted repeatedly.
//
// An upgrade takes three process starts.
// The old server stages artex.new through /api/update/apply and exits with code 75.
// The restarted old version verifies, tests, and installs it, then exits with 75.
// The new version counts a startup attempt and clears the marker once stable.
// Failed verification discards the staged file and keeps the old version.
// Three starts without reaching stability restore artex.old.
package selfupdate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ExitRestart asks the supervisor for an immediate restart without crash backoff.
// Exit 0 stops the supervisor; other exit codes are treated as crashes.
const ExitRestart = 75

const maxAttempts = 3

// Paths holds upgrade files beside the executable. The working directory may be
// / or another unrelated path when running as a service.
type Paths struct {
	Dir     string // Executable directory
	Current string // Currently running binary        artex      / artex.exe
	New     string // Staged new version            artex.new  / artex.new.exe
	Sum     string // New version SHA256 (hex)  artex.new.sha256 / artex.new.exe.sha256
	Old     string // Previous version backup      artex.old  / artex.old.exe
	Marker  string // Upgrade state marker            artex.upgrade.json
}

// ResolvePaths derives upgrade paths from the current executable.
// Windows staged and backup files retain .exe so they remain executable.
func ResolvePaths() (Paths, error) {
	exe, err := os.Executable()
	if err != nil {
		return Paths{}, fmt.Errorf("Failed to locate executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	dir := filepath.Dir(exe)
	name := filepath.Base(exe)
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)

	join := func(suffix string) string { return filepath.Join(dir, stem+suffix+ext) }
	return Paths{
		Dir:     dir,
		Current: exe,
		New:     join(".new"),
		Sum:     join(".new") + ".sha256",
		Old:     join(".old"),
		Marker:  filepath.Join(dir, stem+".upgrade.json"),
	}, nil
}

type marker struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Attempts int    `json:"attempts"`
	StagedAt int64  `json:"staged_at"`
}

func readMarker(path string) (marker, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return marker{}, false
	}
	var m marker
	if json.Unmarshal(b, &m) != nil {
		return marker{}, false
	}
	return m, true
}

func writeMarker(path string, m marker) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func cleanStaged(p Paths) {
	_ = os.Remove(p.New)
	_ = os.Remove(p.Sum)
}

// CompareVersions returns -1, 0, or 1 for a < b, a == b, or a > b.
// ok is false for non-release versions such as dev or git describe output.
// Callers must disable updates for these builds to preserve local changes.
func CompareVersions(a, b string) (int, bool) {
	av, aok := parseVersion(a)
	bv, bok := parseVersion(b)
	if !aok || !bok {
		return 0, false
	}
	for i := range 3 {
		if av[i] != bv[i] {
			if av[i] < bv[i] {
				return -1, true
			}
			return 1, true
		}
	}
	return 0, true
}

func parseVersion(s string) ([3]int, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "v")
	if s == "" {
		return [3]int{}, false
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return [3]int{}, false
	}
	var out [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		out[i] = n
	}
	return out, true
}

// InDocker reports whether the process runs in a container. Updates affect its
// writable layer; recreating the container with docker compose restores the image
// version. The UI uses this distinction to explain update persistence.
func InDocker() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	b, err := os.ReadFile("/proc/1/cgroup")
	if err != nil {
		return false
	}
	s := string(b)
	return strings.Contains(s, "docker") || strings.Contains(s, "containerd")
}
