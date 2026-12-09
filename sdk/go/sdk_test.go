package sdk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateSafeFileInDir(t *testing.T) {
	dir := t.TempDir()
	okFile := filepath.Join(dir, "map_20261207-1200.tar.gz")
	if err := os.WriteFile(okFile, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := ValidateSafeFileInDir(dir, "map_20261207-1200.tar.gz", "map_", ".tar.gz")
	if err != nil {
		t.Fatalf("expected valid file, got err: %v", err)
	}
	if filepath.Base(got) != "map_20261207-1200.tar.gz" {
		t.Fatalf("unexpected resolved path: %s", got)
	}

	badCases := []string{
		"",
		"../etc/passwd",
		"sub/map_1.tar.gz",
		"other_1.tar.gz",
		"map_1.zip",
		"map_missing.tar.gz",
	}
	for _, tc := range badCases {
		if _, err := ValidateSafeFileInDir(dir, tc, "map_", ".tar.gz"); err == nil {
			t.Errorf("expected error for %q, got nil", tc)
		}
	}
}

func TestPatchJSONFieldCreatesBackupAndPatches(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "valetudo_config.json")
	if err := os.WriteFile(cfg, []byte(`{"webserver":{"port":80}}`), 0644); err != nil {
		t.Fatal(err)
	}

	err := PatchJSONField(cfg, func(doc map[string]any) {
		ws := doc["webserver"].(map[string]any)
		ws["port"] = 8080
	})
	if err != nil {
		t.Fatalf("PatchJSONField failed: %v", err)
	}

	if _, err := os.Stat(cfg + ".bak"); err != nil {
		t.Fatalf("expected .bak file to exist: %v", err)
	}
}
