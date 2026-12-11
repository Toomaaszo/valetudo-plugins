package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	sdk "valetudo-plugins/sdk/go"
)

func TestDiscoverPluginManifestsOrderingAndFiltering(t *testing.T) {
	dir := t.TempDir()

	writeManifest := func(sub, content string) {
		p := filepath.Join(dir, sub)
		if err := os.MkdirAll(p, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "plugin.json"), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	writeManifest("_template", `{"id":"template","order":1}`)
	writeManifest("beta", `{"id":"beta","name":"Beta","order":20,"ui_script":"ui.js"}`)
	writeManifest("alpha", `{"id":"alpha","name":"Alpha","order":10,"ui_script":"ui.js"}`)

	found, err := discoverPluginManifests(dir)
	if err != nil {
		t.Fatalf("discoverPluginManifests error: %v", err)
	}
	if len(found) != 2 {
		t.Fatalf("expected 2 plugins (skipping _template), got %d", len(found))
	}
	if found[0].Manifest.ID != "alpha" || found[1].Manifest.ID != "beta" {
		t.Fatalf("unexpected order: %s, %s", found[0].Manifest.ID, found[1].Manifest.ID)
	}
}

func TestInjectAssetsIncludesOnlyEnabledPlugins(t *testing.T) {
	h := &Host{
		plugins: []*ManagedPlugin{
			{
				Manifest: PluginManifest{ID: "p1", UIScript: "ui.js"},
				Enabled:  true,
			},
			{
				Manifest: PluginManifest{ID: "p2", UIScript: "ui.js"},
				Enabled:  false,
			},
		},
	}

	html := []byte("<html><body><div id='root'></div></body></html>")
	out := h.injectAssets(html)

	if !bytes.Contains(out, []byte(`/plugins-sdk/sdk.css`)) {
		t.Errorf("missing sdk.css injection")
	}
	if !bytes.Contains(out, []byte(`/plugins-sdk/sdk.js`)) {
		t.Errorf("missing sdk.js injection")
	}
	if !bytes.Contains(out, []byte(`/plugins-manager/ui.js`)) {
		t.Errorf("missing manager ui.js injection")
	}
	if !bytes.Contains(out, []byte(`/plugins/p1/ui.js`)) {
		t.Errorf("missing enabled plugin p1 ui.js")
	}
	if bytes.Contains(out, []byte(`/plugins/p2/ui.js`)) {
		t.Errorf("disabled plugin p2 should not be injected")
	}
}

func TestHostCatalogCompleteness(t *testing.T) {
	if err := sdk.ValidateCatalog(hostCatalog, sdk.SupportedLangs); err != nil {
		t.Fatalf("hostCatalog completeness error: %v", err)
	}
}

func TestResolveManifestTextAndFallback(t *testing.T) {
	m := PluginManifest{
		ID:          "demo",
		Name:        "Fallback Name",
		Description: "Fallback Desc",
		I18n: map[string]PluginLocalizedText{
			"en": {Name: "English Name", Description: "English Desc"},
			"pl": {Name: "Polska Nazwa", Description: "Polski Opis"},
			"ja": {Name: "日本語名", Description: "日本語の説明"},
		},
	}

	if name, desc := resolveManifestText(m, "pl"); name != "Polska Nazwa" || desc != "Polski Opis" {
		t.Fatalf("unexpected pl manifest text: %q / %q", name, desc)
	}
	if name, desc := resolveManifestText(m, "ja"); name != "日本語名" || desc != "日本語の説明" {
		t.Fatalf("unexpected ja manifest text: %q / %q", name, desc)
	}
	if name, desc := resolveManifestText(m, "nl"); name != "English Name" || desc != "English Desc" {
		t.Fatalf("expected fallback to en for unsupported language, got %q / %q", name, desc)
	}
}

func TestBundledPluginManifestsHaveAllSupportedLanguages(t *testing.T) {
	pluginIDs := []string{"map-backup", "map-resegment", "_template"}
	for _, pid := range pluginIDs {
		p := filepath.Join("..", "..", "..", "plugins", pid, "plugin.json")
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		var m PluginManifest
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("parse %s: %v", p, err)
		}
		for _, lang := range sdk.SupportedLangs {
			loc, ok := m.I18n[lang]
			if !ok || strings.TrimSpace(loc.Name) == "" || strings.TrimSpace(loc.Description) == "" {
				t.Errorf("plugin %s missing name/description for lang %q", pid, lang)
			}
		}
	}
}

func TestHostErrorLocalizationByAcceptLanguage(t *testing.T) {
	h := &Host{
		valetudo: sdk.NewValetudoClient("http://127.0.0.1:1"),
		byID:     make(map[string]*ManagedPlugin),
	}

	reqPL := httptest.NewRequest(http.MethodGet, "/plugins/missing/api/status", nil)
	reqPL.Header.Set("Accept-Language", "pl-PL,pl;q=0.9")
	recPL := httptest.NewRecorder()
	h.ServeHTTP(recPL, reqPL)
	if !strings.Contains(recPL.Body.String(), "nie znaleziono pluginu") {
		t.Fatalf("expected Polish error response, got %s", recPL.Body.String())
	}

	reqFallback := httptest.NewRequest(http.MethodGet, "/plugins/missing/api/status", nil)
	reqFallback.Header.Set("Accept-Language", "sv-SE,nl;q=0.8")
	recFallback := httptest.NewRecorder()
	h.ServeHTTP(recFallback, reqFallback)
	if !strings.Contains(recFallback.Body.String(), "plugin not found") {
		t.Fatalf("expected English fallback error response, got %s", recFallback.Body.String())
	}
}

func extractI18nUseBlock(js string) (string, bool) {
	markerIdx := strings.Index(js, `.use("`)
	if markerIdx < 0 {
		return "", false
	}
	braceStart := strings.IndexByte(js[markerIdx:], '{')
	if braceStart < 0 {
		return "", false
	}
	start := markerIdx + braceStart
	depth := 0
	inStr := false
	escaped := false
	for i := start; i < len(js); i++ {
		ch := js[i]
		if inStr {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inStr = false
			}
			continue
		}
		switch ch {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return js[start : i+1], true
			}
		}
	}
	return "", false
}

func TestFrontendJSTranslationCatalogsCompleteness(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	jsFiles := []string{
		filepath.Join(root, "sdk", "ui", "sdk.js"),
		filepath.Join(root, "manager", "ui", "manager-ui.js"),
		filepath.Join(root, "plugins", "map-backup", "ui", "ui.js"),
		filepath.Join(root, "plugins", "map-resegment", "ui", "ui.js"),
		filepath.Join(root, "plugins", "_template", "ui", "ui.js"),
	}
	unquotedLangKeyRe := regexp.MustCompile(`(?m)^(\s*)([a-z]{2})(\s*:\s*\{)`)

	for _, f := range jsFiles {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		objLiteral, ok := extractI18nUseBlock(string(raw))
		if !ok {
			t.Fatalf("could not find i18n.use(...) catalog object in %s", f)
		}
		jsonStr := unquotedLangKeyRe.ReplaceAllString(objLiteral, `$1"$2"$3`)
		var translations map[string]map[string]string
		if err := json.Unmarshal([]byte(jsonStr), &translations); err != nil {
			t.Fatalf("parse i18n catalog in %s as JSON failed: %v", f, err)
		}
		if err := sdk.ValidateCatalog(sdk.NewCatalog(translations), sdk.SupportedLangs); err != nil {
			t.Errorf("frontend catalog validation failed in %s: %v", f, err)
		}
	}
}
