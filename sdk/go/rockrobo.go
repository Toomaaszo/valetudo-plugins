package sdk

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ResolveRockroboGlobs expands glob patterns inside rockroboDir and returns unique,
// sorted, existing regular file basenames.
func ResolveRockroboGlobs(rockroboDir string, patterns []string) ([]string, error) {
	info, err := os.Stat(rockroboDir)
	if err != nil || !info.IsDir() {
		return nil, sdkCatalog.Err("rockrobo.dir_not_found", Params{"dir": rockroboDir}, err)
	}

	seen := make(map[string]bool)
	files := make([]string, 0)
	for _, pat := range patterns {
		pat = strings.TrimSpace(pat)
		if pat == "" || strings.ContainsAny(pat, `/\`) || strings.Contains(pat, "..") {
			continue
		}
		matches, err := filepath.Glob(filepath.Join(rockroboDir, pat))
		if err != nil {
			continue
		}
		for _, m := range matches {
			st, err := os.Stat(m)
			if err != nil || st.IsDir() {
				continue
			}
			base := filepath.Base(m)
			if !seen[base] {
				seen[base] = true
				files = append(files, base)
			}
		}
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, sdkCatalog.Err("rockrobo.no_matching_files", Params{"dir": rockroboDir}, nil)
	}
	return files, nil
}

// StopWatchDoge stops Roborock's rrwatchdoge/RoboController/AppProxy safely before mutating /mnt/data/rockrobo.
func StopWatchDoge(ctx context.Context) {
	script := `
export PATH="/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
if command -v initctl >/dev/null 2>&1; then
    initctl stop rrwatchdoge >/dev/null 2>&1 || true
elif command -v stop >/dev/null 2>&1; then
    stop rrwatchdoge >/dev/null 2>&1 || true
fi
for _ in 1 2 3 4 5; do
    if ! ps w 2>/dev/null | grep -Eq '[R]oboController|[A]ppProxy'; then
        break
    fi
    sleep 1
done
killall -9 WatchDoge RoboController RoboControllerM RoboControllerR AppProxy >/dev/null 2>&1 || true
sleep 1
`
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", script)
	_ = cmd.Run()
}

// ScheduleReboot flushes filesystems and triggers a delayed (or immediate) system reboot.
func ScheduleReboot(delaySec int) error {
	_ = exec.Command("/bin/sync").Run()
	if delaySec > 0 {
		cmdStr := fmt.Sprintf("nohup sh -c 'sleep %d && /sbin/reboot' >/dev/null 2>&1 </dev/null &", delaySec)
		return exec.Command("/bin/sh", "-c", cmdStr).Run()
	}
	return exec.Command("/sbin/reboot").Run()
}

// BackupRockroboFiles archives matching files from rockroboDir atomically into archivePath (.tar.gz).
func BackupRockroboFiles(ctx context.Context, rockroboDir, archivePath string, patterns []string) ([]string, error) {
	files, err := ResolveRockroboGlobs(rockroboDir, patterns)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(archivePath), 0755); err != nil {
		return nil, err
	}

	tmpPath := fmt.Sprintf("%s.tmp.%d", archivePath, time.Now().UnixNano())
	defer os.Remove(tmpPath)

	args := append([]string{"-czf", tmpPath, "-C", rockroboDir}, files...)
	cmd := exec.CommandContext(ctx, "tar", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("tar create failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	if err := os.Rename(tmpPath, archivePath); err != nil {
		return nil, err
	}
	_ = exec.Command("/bin/sync").Run()
	return files, nil
}

// RestoreRockroboArchive validates a .tar.gz archive, stops WatchDoge, extracts files into rockroboDir, and reboots.
func RestoreRockroboArchive(ctx context.Context, rockroboDir, archivePath string, rebootDelaySec int) error {
	if _, err := os.Stat(archivePath); err != nil {
		return sdkCatalog.Err("rockrobo.backup_not_found", Params{"error": err.Error()}, err)
	}
	if info, err := os.Stat(rockroboDir); err != nil || !info.IsDir() {
		return sdkCatalog.Err("rockrobo.dir_not_found", Params{"dir": rockroboDir}, err)
	}

	// Verify archive integrity before touching active robot files
	checkCmd := exec.CommandContext(ctx, "tar", "-tzf", archivePath)
	if out, err := checkCmd.CombinedOutput(); err != nil {
		return sdkCatalog.Err("rockrobo.corrupt_archive", Params{"error": err.Error(), "output": strings.TrimSpace(string(out))}, err)
	}

	StopWatchDoge(ctx)

	extractCmd := exec.CommandContext(ctx, "tar", "-xzf", archivePath, "-C", rockroboDir)
	if out, err := extractCmd.CombinedOutput(); err != nil {
		return sdkCatalog.Err("rockrobo.extract_failed", Params{"error": err.Error(), "output": strings.TrimSpace(string(out))}, err)
	}
	return ScheduleReboot(rebootDelaySec)
}

// RemoveRockroboFiles verifies requiredKeepFile (e.g. "last_map") exists, stops WatchDoge,
// removes the specified filenames from rockroboDir, and schedules a reboot.
func RemoveRockroboFiles(ctx context.Context, rockroboDir, requiredKeepFile string, removeNames []string, rebootDelaySec int) error {
	if requiredKeepFile != "" {
		if _, err := os.Stat(filepath.Join(rockroboDir, requiredKeepFile)); err != nil {
			return sdkCatalog.Err("rockrobo.missing_keep_file", Params{"file": requiredKeepFile, "dir": rockroboDir}, err)
		}
	}
	if len(removeNames) == 0 {
		return sdkCatalog.Err("rockrobo.no_files_to_remove", nil, nil)
	}

	StopWatchDoge(ctx)

	for _, name := range removeNames {
		if name == "" || strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
			continue
		}
		_ = os.Remove(filepath.Join(rockroboDir, name))
	}
	return ScheduleReboot(rebootDelaySec)
}
