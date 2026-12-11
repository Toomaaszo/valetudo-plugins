package sdk

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ValidateSafeFileInDir checks that name is a single-segment filename in dir
// matching optional prefix/suffix, prevents path traversal, and verifies it is an existing file.
func ValidateSafeFileInDir(dir, name, prefix, suffix string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsAny(name, `/\`) || name == "." || name == ".." || strings.Contains(name, "..") {
		return "", sdkCatalog.Err("path.invalid_filename", nil, nil)
	}
	if filepath.Base(name) != name {
		return "", sdkCatalog.Err("path.invalid_filename", nil, nil)
	}
	if prefix != "" && !strings.HasPrefix(name, prefix) {
		return "", sdkCatalog.Err("path.invalid_prefix", nil, nil)
	}
	if suffix != "" && !strings.HasSuffix(name, suffix) {
		return "", sdkCatalog.Err("path.invalid_extension", nil, nil)
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	full := filepath.Join(absDir, name)
	rel, err := filepath.Rel(absDir, full)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", sdkCatalog.Err("path.invalid_path", nil, nil)
	}

	info, err := os.Stat(full)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", sdkCatalog.Err("path.file_not_found", nil, err)
		}
		return "", err
	}
	if info.IsDir() {
		return "", sdkCatalog.Err("path.target_is_dir", nil, nil)
	}
	return full, nil
}

// IsPortAvailable probes both 127.0.0.1 and wildcard bind for a TCP port.
func IsPortAvailable(port int) bool {
	ln1, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	_ = ln1.Close()
	ln2, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return false
	}
	_ = ln2.Close()
	return true
}

// FindFreePort returns the first available TCP port in [start, end], skipping excluded ports.
func FindFreePort(start, end int, excludeCSV string) (int, error) {
	excluded := make(map[int]bool)
	for _, tok := range strings.Split(excludeCSV, ",") {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if p, err := strconv.Atoi(tok); err == nil {
			excluded[p] = true
		}
	}
	for p := start; p <= end; p++ {
		if excluded[p] {
			continue
		}
		if IsPortAvailable(p) {
			return p, nil
		}
	}
	return 0, fmt.Errorf("no free TCP port found in range %d..%d", start, end)
}
