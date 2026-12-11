package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdk "valetudo-plugins/sdk/go"
)

func TestResegmentCatalogCompleteness(t *testing.T) {
	if err := sdk.ValidateCatalog(resegmentCatalog, sdk.SupportedLangs); err != nil {
		t.Fatalf("resegmentCatalog completeness error: %v", err)
	}
}

func TestResegmentLocalizedErrorResponses(t *testing.T) {
	app := &App{
		cfg:      Config{CheckpointDir: t.TempDir()},
		valetudo: sdk.NewValetudoClient("http://127.0.0.1:1"),
	}

	reqJA := httptest.NewRequest(http.MethodPost, "/api/prepare", nil)
	reqJA.Header.Set("Accept-Language", "ja-JP,ja;q=0.9")
	recJA := httptest.NewRecorder()
	app.handlePrepare(recJA, reqJA)
	if !strings.Contains(recJA.Body.String(), "作業用バックアップ") {
		t.Fatalf("expected Japanese checkpoint-required error, got %s", recJA.Body.String())
	}

	reqFallback := httptest.NewRequest(http.MethodPost, "/api/prepare", nil)
	reqFallback.Header.Set("Accept-Language", "fi-FI,da;q=0.8")
	recFallback := httptest.NewRecorder()
	app.handlePrepare(recFallback, reqFallback)
	if !strings.Contains(recFallback.Body.String(), "create a working segmentation backup first") {
		t.Fatalf("expected English fallback error, got %s", recFallback.Body.String())
	}
}
