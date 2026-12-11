package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdk "valetudo-plugins/sdk/go"
)

func TestMapBackupCatalogCompleteness(t *testing.T) {
	if err := sdk.ValidateCatalog(appCatalog, sdk.SupportedLangs); err != nil {
		t.Fatalf("map-backup appCatalog completeness error: %v", err)
	}
}

func TestMapBackupLocalizedErrorResponses(t *testing.T) {
	app := &App{cfg: Config{BackupDir: t.TempDir(), BackupPrefix: "map_"}}

	reqDE := httptest.NewRequest(http.MethodPost, "/api/restore", strings.NewReader("{bad"))
	reqDE.Header.Set("Accept-Language", "de-DE,de;q=0.9")
	recDE := httptest.NewRecorder()
	app.handleRestore(recDE, reqDE)
	if !strings.Contains(recDE.Body.String(), "ungültiges JSON") {
		t.Fatalf("expected German invalid JSON message, got %s", recDE.Body.String())
	}

	reqFallback := httptest.NewRequest(http.MethodPost, "/api/restore", strings.NewReader("{bad"))
	reqFallback.Header.Set("Accept-Language", "it-IT")
	recFallback := httptest.NewRecorder()
	app.handleRestore(recFallback, reqFallback)
	if !strings.Contains(recFallback.Body.String(), "invalid JSON") {
		t.Fatalf("expected English fallback message, got %s", recFallback.Body.String())
	}
}
