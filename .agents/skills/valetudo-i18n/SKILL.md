---
name: valetudo-i18n
description: >-
  Mandatory 8-language localization (i18n) guide and checklist for valetudo-plugins.
  Use whenever adding a new feature, creating a new plugin, or modifying any
  user-facing UI text, plugin.json metadata, or backend API error/report message.
---

# Valetudo Plugins i18n (Mandatory 8 Languages)

Every new or modified user-facing string across `sdk/`, `manager/`, and `plugins/` **MUST** be localized into all **8 supported languages** automatically — without waiting for the user to ask for translations.

## Supported Languages & Fallback Rule

- **Required language codes:** `en`, `pl`, `de`, `es`, `fr`, `zh`, `ko`, `ja` (defined in `sdk/go/i18n.go` as `sdk.SupportedLangs` and in `sdk/ui/sdk.js` as `SUPPORTED_LANGS`).
- **Default language:** Resolved automatically from the browser (`navigator.languages` / `navigator.language` in the frontend; `Accept-Language` HTTP header in the backend, sent automatically by `SDK.apiFetch`).
- **Fallback:** Always **`en`** (English) whenever the browser language is unsupported or a translation key is missing.

## Localization Rules by Layer

### 1. Frontend (`sdk/ui/sdk.js`, `manager/ui/manager-ui.js`, `plugins/<id>/ui/ui.js`)
- Register a namespaced translator via:
  ```javascript
  var t = SDK.i18n.use("<namespace>", {
    en: { ... },
    pl: { ... },
    de: { ... },
    es: { ... },
    fr: { ... },
    zh: { ... },
    ko: { ... },
    ja: { ... }
  });
  ```
- Use named placeholders (`{name}`, `{count}`, `{error}`, `{rooms}`, `{area}`) — **never** concatenate sentence fragments across conditionals (use separate full-sentence keys instead, e.g. `confirm.enable_body` / `confirm.disable_body`, so word order stays natural in `de`, `ja`, `ko`, `zh`, `es`, `fr`).
- Use `SDK.i18n.localizeManifest(plugin)` when rendering plugin names/descriptions from manager API responses.
- Never hardcode user-visible strings outside the `i18n.use(...)` dictionary.

### 2. Plugin Manifests (`plugins/<id>/plugin.json`)
- Top-level `"name"` and `"description"` MUST be in English (`en`) as universal fallback.
- `"i18n"` MUST include `"name"` and `"description"` for all 8 languages (`en`, `pl`, `de`, `es`, `fr`, `zh`, `ko`, `ja`).

### 3. Go Backends (`sdk/go`, `manager/cmd/valetudo-plugin-host`, `plugins/<id>/cmd/<binary>`)
- Define a package catalog using `sdk.NewCatalog(map[string]map[string]string{ ... })` with all 8 languages and `{named}` placeholders.
- Resolve request language via `lang := sdk.RequestLang(r)` in every HTTP handler.
- Render localized messages via `catalog.T(lang, "key", sdk.Params{...})`.
- Wrap or forward SDK errors with `sdk.LocalizeError(lang, err)` (note: `catalog.T` automatically localizes any `error` value passed inside `sdk.Params`).
- Keep internal log lines (`log.Printf`) and `error.Error()` defaults in English.

## Mandatory Verification Checklist

Before finishing any task that adds or modifies user-facing text:
1. Confirm every new/edited key exists in all 8 languages (`en`, `pl`, `de`, `es`, `fr`, `zh`, `ko`, `ja`) with identical `{placeholder}` names.
2. Confirm no leftover hardcoded user-facing strings remain in `.js`, `.go`, or `plugin.json`.
3. If adding a new plugin:
   - Add a `main_test.go` calling `sdk.ValidateCatalog(catalog, sdk.SupportedLangs)`.
   - Register the new plugin in `TestBundledPluginManifestsHaveAllSupportedLanguages` and `TestFrontendJSTranslationCatalogsCompleteness` inside `manager/cmd/valetudo-plugin-host/main_test.go`.
4. Run `go test ./...` (or `.\tools\build.ps1 -Target all`) to verify 100% key parity and placeholder parity across all 8 languages.
