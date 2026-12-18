# Plugin Manifest & SDK Quick Reference

## `plugin.json` Schema

```json
{
  "id": "my-plugin",
  "name": "My Plugin Title",
  "version": "1.0.0",
  "description": "Short English fallback description",
  "i18n": {
    "en": { "name": "My Plugin Title", "description": "Short English description" },
    "pl": { "name": "...", "description": "..." },
    "de": { "name": "...", "description": "..." },
    "es": { "name": "...", "description": "..." },
    "fr": { "name": "...", "description": "..." },
    "zh": { "name": "...", "description": "..." },
    "ko": { "name": "...", "description": "..." },
    "ja": { "name": "...", "description": "..." }
  },
  "enabled": true,
  "order": 30,
  "routes": ["#/options/map_management"],
  "ui_script": "ui.js",
  "backend": {
    "type": "http-daemon",
    "binary": "my-plugin-plugin",
    "args": ["-config", "config.json"]
  }
}
```

- `backend.type`: `"http-daemon"` (Go binary supervised by host over `/var/run/valetudo-plugins/<id>.sock`) or `"none"` (pure frontend plugin).
- When `backend.type == "http-daemon"`, the host passes flags automatically:
  `-socket /var/run/valetudo-plugins/<id>.sock -valetudo-api http://127.0.0.1:<port> -plugin-dir <dir>` plus `backend.args`.
- The host strips `/plugins/<id>` before proxying to the Unix socket, so the Go `http.ServeMux` registers `/api/...`.
- Persistent plugin data on the robot MUST be stored under `/mnt/data/valetudo-plugins/data/<id>/`.

## `sdk/go` Exports (`import sdk "valetudo-plugins/sdk/go"`)

- `sdk.RunPluginUnixServer(socketPath string, handler http.Handler) error`
- `sdk.NewValetudoClient(baseURL string) *ValetudoClient`
  - `.DoJSON(ctx, authHeader, method, endpoint, body, out) (int, error)`
  - `.FetchRobotStatus(ctx, authHeader) (value, flag string, err error)`
- `sdk.WriteJSON(w, status, payload)` / `sdk.WriteError(w, status, msg)`
- `sdk.DecodeJSONLimit(r, &dst, maxBytes)`
- `sdk.WriteJSONFileAtomic(path, v)` / `sdk.PatchJSONField(path, mutate)`
- `sdk.ValidateSafeFileInDir(dir, name, prefix, suffix) (string, error)`
- `sdk.BackupRockroboFiles(ctx, rockroboDir, archivePath, patterns) ([]string, error)`
- `sdk.RestoreRockroboArchive(ctx, rockroboDir, archivePath, rebootDelaySec) error`
- `sdk.RemoveRockroboFiles(ctx, rockroboDir, requiredKeepFile, removeNames, rebootDelaySec) error`
- `sdk.RunBashScript(ctx, scriptPath, extraEnv, args...) (string, error)`
- i18n (`sdk/go/i18n.go`): `sdk.DefaultLang` (`"en"`), `sdk.SupportedLangs` (`en, pl, de, es, fr, zh, ko, ja`), `sdk.ResolveLang(acceptLanguage)`, `sdk.RequestLang(r)`, `sdk.NewCatalog(translations)`, `sdk.Params`, `sdk.LocalizeError(lang, err)`, `sdk.ValidateCatalog(c, sdk.SupportedLangs)`

## `sdk/ui` Exports (`window.ValetudoPluginsSDK`)

- `SDK.registerPanel({ id, routes, order, title, subtitle, mount(ctx), onShow(ctx) })`
  - `ctx.list`, `ctx.headerActions`, `ctx.setSubtitle(s)`
  - `ctx.setProgress(percentOrNull, label)` / `ctx.clearProgress()`
  - `ctx.setStatus(text, "info"|"success"|"error", reportLines?)` / `ctx.clearStatus()`
  - `ctx.refreshTheme()`
- `SDK.i18n`: `getLang()`, `resolveLang(candidates, supported?)`, `getSupportedLangs()`, `register(ns, dictByLang)`, `use(ns, dictByLang) -> t(key, params?)`, `t(ns, key, params?)`, `format(tpl, params)`, `localizeManifest(plugin)`
- `SDK.apiFetch(url, options)` (automatically sends `Accept-Language: SDK.i18n.getLang()`)
- `SDK.confirm(title, message) -> Promise<boolean>`
- `SDK.notify(message, "info"|"success"|"warning"|"error", durationMs?)`
- `SDK.pollUntilOnline(ctx, opts?)`
- `SDK.formatBytes(bytes)`
- `SDK.ui`: `row`, `stackRow`, `backupControl({ mode: "single"|"multi", ... })`, `divider`, `button(label, variant, onClick)`, `select(ariaLabel, onChange)`, `checkbox(label, checked, onChange)`, `badge(text, variant)`, `icon(svgPathD)`
