# Valetudo Plugins Monorepo — Project Rules (Antigravity Rules)

This project is a unified environment (Variant A) for building plugins for **Valetudo** on a rooted **Roborock S5** vacuum.

## 1. Target Environment (Roborock S5)
- **Hardware / OS:** `armv7l`, Linux `3.4.39`, Ubuntu 14.04.3 LTS / BusyBox, **510 MB RAM**.
- **Firmware:** Roborock `3.5.8_002034` (`RoboController` and `AppProxy` managed by Upstart `/etc/init/rrwatchdoge.conf`).
- **Valetudo:** `2026.05.0` (binary `/usr/local/bin/valetudo`, config `/mnt/data/valetudo_config.json`, React + MUI v5 UI, `IBM Plex Sans`, hash routing `#/...`).
- **Tools available on the robot:** `bash`, `sh`, `busybox`, `tar`, `gzip`, `curl`, `wget`, `initctl`/`stop`, `start-stop-daemon`. **Not available:** `python`, `node`, `nginx`, `pidof` (use `ps w | grep -Eq '[N]ame'` to check running processes).
- **Compilation:** static Go binaries without CGO (`CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7`, Go `1.22`, **zero external dependencies** in `go.mod`).

## 2. Variant A Architecture (Mandatory)
- **Single Host / Manager (`manager/cmd/valetudo-plugin-host`):** runs as the sole reverse proxy on `:80 -> Valetudo :8080` (dynamic `/etc/init/S<NN>valetudo-plugins` and dynamic ports), injecting the shared SDK (`/plugins-sdk/sdk.css`, `/plugins-sdk/sdk.js`), manager panel (`/plugins-manager/ui.js`), and UI scripts of enabled plugins (`/plugins/<id>/ui.js`).
- **Plugins (`plugins/<id>/`):**
  - Every plugin must include a valid `plugin.json` manifest.
  - Persistent plugin data stored on the robot MUST go under `/mnt/data/valetudo-plugins/data/<id>/`.
  - A plugin backend (`backend.type = "http-daemon"`) is launched by the host and communicates exclusively over a **Unix Domain Socket** (`/var/run/valetudo-plugins/<id>.sock`) — never allocate its own TCP ports or its own reverse proxy!
  - Pure UI plugins (using only Valetudo's `/api/v2/*`) set `"backend": { "type": "none" }`.
  - Basic Auth is verified by the host before forwarding requests to `/plugins/<id>/api/*`.

## 3. Mandatory Shared SDK & UI-First Workflow
- **Visualize first, code second (mandatory for UI changes):** When creating a new plugin and before any significant layout/visual change to an existing plugin, **first produce an interactive HTML visualization (`generative_ui` artifact) and obtain user approval**; only implement the code changes after approval.
- **Frontend (`sdk/ui`):** Every plugin MUST use `window.ValetudoPluginsSDK`:
  - `SDK.registerPanel(...)` to mount panels (zero custom `MutationObserver`, zero duplicated CSS/MUI),
  - `SDK.i18n.use("<namespace>", { en, pl, de, es, fr, zh, ko, ja })` for all UI strings (zero hardcoded strings),
  - `SDK.ui.*` (`row`, `stackRow`, `backupControl`, `divider`, `button`, `select`, `checkbox`, `badge`) for building UI (for any backup/restore/delete workflow, exclusively use `SDK.ui.backupControl` in `"single"` or `"multi"` mode),
  - `ctx.setProgress(...)` / `ctx.clearProgress()` for long-running operations,
  - `ctx.setStatus(...)` and `SDK.notify(...)` for user feedback,
  - `SDK.confirm(...)` before any destructive, overwriting, or rebooting action,
  - `SDK.pollUntilOnline(ctx)` after any operation that reboots the vacuum.
- **Backend (`sdk/go`):** Every Go plugin MUST use `valetudo-plugins/sdk/go` (`RunPluginUnixServer`, `ValetudoClient`, `WriteJSON`, `WriteError`, `DecodeJSONLimit`, `ValidateSafeFileInDir`, `BackupRockroboFiles`, `RestoreRockroboArchive`, `RemoveRockroboFiles`, `RunBashScript`, `NewCatalog`, `RequestLang`, `ResolveLang`, `LocalizeError`, `ValidateCatalog`).

## 4. Mandatory Localization (i18n — 8 Languages)
- **Strict rule (automatic, without needing reminders):** Every new feature, new plugin, and every change to existing user-facing text (UI labels, buttons, tooltips, badges, statuses, progress labels, toasts, confirmation dialogs, `plugin.json` manifests, backend API errors/warnings/reports, host HTML pages) **MUST** be translated simultaneously into all **8 supported languages**: **`en`, `pl`, `de`, `es`, `fr`, `zh`, `ko`, `ja`**.
- **Language detection and fallback:** The default language is detected from the browser (`navigator.languages` / `navigator.language` and the HTTP `Accept-Language` header, sent automatically by `SDK.apiFetch`), with automatic fallback to English (**`en`**) for unsupported languages.
- **Zero hardcoded strings and zero mid-sentence concatenation:**
  - **Frontend (`sdk/ui`, `manager/ui`, `plugins/*/ui/ui.js`):** exclusively use `SDK.i18n.use("<namespace>", { en, pl, de, es, fr, zh, ko, ja })` and named placeholders `{key}` (never concatenate sentence fragments, as word order in `de`, `ja`, `ko`, `zh` differs from `en`/`pl`).
  - **Manifests (`plugins/*/plugin.json`):** top-level `name` and `description` fields MUST be in English (`en`), and the `"i18n"` section MUST contain translated `"name"` and `"description"` entries for all 8 languages (`en`, `pl`, `de`, `es`, `fr`, `zh`, `ko`, `ja`).
  - **Go Backend (`sdk/go`, `manager`, `plugins/*/cmd/*/main.go`):** use `sdk.NewCatalog(...)`, `sdk.RequestLang(r)`, `sdk.LocalizeError(lang, err)`, and named placeholders `{key}`.
- **Completeness verification:** Every Go catalog, every `plugin.json`, and every plugin `.js` file must pass key and placeholder completeness checks for `sdk.SupportedLangs` (`sdk.ValidateCatalog` + tests in `go test ./...` / `.\tools\build.ps1`). When adding a new plugin, register it in the manifest and frontend i18n completeness tests in `manager/cmd/valetudo-plugin-host/main_test.go`.

## 5. Safety, File Standards & Agent Customizations
- Every operation modifying files under `/mnt/data/rockrobo` must:
  1. support or verify a backup,
  2. safely stop `rrwatchdoge` before writing/deleting map files,
  3. call `sync` before rebooting.
- All Linux files (`*.sh`, `*.init`, `*.json`, `*.js`, `*.css`, `*.go`) MUST use **`LF` (`\n`)** line endings, never `CRLF`.
- **English-only agent & skill definitions:** All agent instructions, rules, custom agents, skills, references, and hook scripts (`AGENTS.md`, `.agents/**`) MUST be written in **English** (and must never contain private or machine-specific data such as local IP addresses, credentials, or personal file paths).
- Do not modify files outside this repository without explicit user request.

## 6. Project Skills
- Creating a new plugin → activate the **`create-valetudo-plugin`** skill (interactive wizard).
- Working with UI SDK components → activate the **`valetudo-ui-sdk`** skill.
- Translations and i18n (mandatory 8 languages) → activate the **`valetudo-i18n`** skill.
- Building and deploying to the vacuum → activate the **`deploy-roborock`** skill.
- Roborock S5 and Valetudo technical details → `docs/roborock-s5-valetudo.md`.
