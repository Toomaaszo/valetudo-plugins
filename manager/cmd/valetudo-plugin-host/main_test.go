package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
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
