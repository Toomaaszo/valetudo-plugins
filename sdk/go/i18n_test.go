package sdk

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestResolveLangBrowserAndFallback(t *testing.T) {
	cases := []struct {
		header string
		want   string
	}{
		{"", "en"},
		{"*", "en"},
		{"nl-NL,nl;q=0.9,sv-SE;q=0.8,it;q=0.7", "en"},
		{"pl-PL,pl;q=0.9,en-US;q=0.8,en;q=0.7", "pl"},
		{"de-AT,de;q=0.9", "de"},
		{"es-419,es;q=0.9", "es"},
		{"fr-CA,fr;q=0.9", "fr"},
		{"zh-Hans-CN,zh-CN;q=0.9,zh;q=0.8", "zh"},
		{"zh_TW", "zh"},
		{"ko-KR,ko;q=0.9", "ko"},
		{"ja-JP,ja;q=0.9", "ja"},
		{"en-GB,en;q=0.9", "en"},
		{"pt-BR,it-IT;q=0.9,de-DE;q=0.8,pl;q=0.7", "de"},
		{"pl;q=0.5,ja-JP;q=0.9,en;q=0.8", "ja"},
		{"pl;q=0,fr;q=0.7", "fr"},
		{"pl;q=0", "en"},
	}

	for _, tc := range cases {
		if got := ResolveLang(tc.header); got != tc.want {
			t.Errorf("ResolveLang(%q) = %q, want %q", tc.header, got, tc.want)
		}
	}
}

func TestRequestLang(t *testing.T) {
	if got := RequestLang(nil); got != "en" {
		t.Fatalf("RequestLang(nil) = %q, want en", got)
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Language", "ko-KR,ko;q=0.9,en-US;q=0.8")
	if got := RequestLang(req); got != "ko" {
		t.Fatalf("RequestLang(ko-KR) = %q, want ko", got)
	}
}

func TestFormatTemplateSinglePass(t *testing.T) {
	got := FormatTemplate("Error in {name}: {error}", Params{
		"name":  "{error}",
		"error": "boom",
	})
	want := "Error in {error}: boom"
	if got != want {
		t.Fatalf("FormatTemplate got %q, want %q", got, want)
	}
}

func TestSDKCatalogCompleteness(t *testing.T) {
	if err := ValidateCatalog(sdkCatalog, SupportedLangs); err != nil {
		t.Fatalf("sdkCatalog completeness error: %v", err)
	}
}

func TestI18nErrorAndNestedLocalization(t *testing.T) {
	_, err := ValidateSafeFileInDir(t.TempDir(), "../passwd", "map_", ".tar.gz")
	if err == nil {
		t.Fatal("expected path traversal validation error")
	}
	if err.Error() != "invalid filename" {
		t.Fatalf("expected English Error(), got %q", err.Error())
	}
	if plMsg := LocalizeError("pl-PL", err); plMsg != "nieprawidłowa nazwa pliku" {
		t.Fatalf("expected Polish message, got %q", plMsg)
	}
	if jaMsg := LocalizeError("ja-JP", err); jaMsg != "無効なファイル名です" {
		t.Fatalf("expected Japanese message, got %q", jaMsg)
	}
	if fbMsg := LocalizeError("nl-NL", err); fbMsg != "invalid filename" {
		t.Fatalf("expected English fallback for nl-NL, got %q", fbMsg)
	}

	outer := NewCatalog(map[string]map[string]string{
		"en": {"wrap": "outer: {error}"},
		"pl": {"wrap": "zewnętrzny: {error}"},
	})
	if got := outer.T("pl", "wrap", Params{"error": err}); !strings.Contains(got, "nieprawidłowa nazwa pliku") {
		t.Fatalf("expected nested error localization in Polish, got %q", got)
	}
}
