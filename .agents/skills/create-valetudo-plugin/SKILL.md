---
name: create-valetudo-plugin
description: >-
  Interactive wizard for designing and scaffolding a new Valetudo plugin inside
  the valetudo-plugins monorepo (Variant A). Use whenever the user asks to
  create, design, plan, or add a new plugin for Valetudo / Roborock S5.
---

# Create Valetudo Plugin (Interactive Wizard)

This skill guides the user step-by-step through specifying and building a new plugin that conforms strictly to the `valetudo-plugins` unified architecture (`sdk/go`, `sdk/ui`, `manager`).

Before scaffolding, read [manifest-and-sdk.md](./references/manifest-and-sdk.md) if you need to check exact `plugin.json` fields or SDK signatures.

## Step 1: Interactive Discovery Wizard

Ask the user structured multiple-choice questions using `ask_question` (group 2–4 questions at a time so the flow feels like a smooth wizard; skip any question the user already answered in their prompt):

1. **Identity & Target View**
   - Plugin ID (`kebab-case`, e.g. `cleaning-scheduler`), display title, and short description (will be stored in English as default and localized into all 8 supported languages: `en`, `pl`, `de`, `es`, `fr`, `zh`, `ko`, `ja`).
   - Where in Valetudo UI should its panel appear?
     - `#/options/map_management` (Map Management)
     - `#/options/valetudo` (Valetudo Options)
     - `#/robot/settings` (Robot Settings)
     - `#/robot/total_statistics` (Total Statistics)
     - Multiple routes / other hash route

2. **Backend & Device Access**
   - What backend does the plugin need?
     - `http-daemon` (Go binary over Unix socket — needed for file access, bash scripts, stateful storage, or multi-step Valetudo API orchestration)
     - `none` (Pure UI plugin calling Valetudo `/api/v2/*` directly from browser — zero extra RAM)
   - Does it touch `/mnt/data/rockrobo` or trigger a reboot?
     - If yes: require single pre-edit safety backup or confirmation dialog + `rrwatchdoge` stop + `SDK.pollUntilOnline(ctx)`.

3. **UI Components & Behaviors (from `sdk/ui`)**
   - Which shared behaviors are needed? (multi-select):
     - Simple action row(s) with buttons (`SDK.ui.row`)
     - Dropdown selector + actions (`SDK.ui.stackRow` + `SDK.ui.select`)
     - Checkboxes / options (`withOptions: true`)
     - Progress bar (`ctx.setProgress`) & toast notifications (`SDK.notify`)
     - Detailed action/warning report list (`ctx.setStatus(msg, type, lines)`)
     - Confirmation modal (`SDK.confirm`) before destructive actions
     - Reboot & auto-refresh polling (`SDK.pollUntilOnline`)

4. **Confirm Specification**
   - Present a concise summary table (ID, route, panel `order`, backend endpoints, files to create, safety guards).

## Step 2: Interactive UI Visualization & User Approval (MANDATORY)

Before writing ANY plugin code:
1. Read the built-in `generative_ui` skill and generate a self-contained interactive HTML mockup artifact showing how the new plugin panel will look inside Valetudo's target route (including realistic states, button enable/disable rules, and mobile/desktop proportions).
2. Present the artifact link to the user and explicitly wait for approval or requested tweaks.
3. Proceed to Step 3 **only after** the user approves the visualization.

## Step 3: Scaffold from Template

Use `plugins/_template/` as the structural baseline and follow the **`valetudo-i18n`** skill so **every user-facing string is localized in all 8 languages (`en`, `pl`, `de`, `es`, `fr`, `zh`, `ko`, `ja`) with automatic browser detection and `en` fallback**:
- `plugins/<id>/plugin.json` — valid manifest (`id`, English `name` & `description`, `i18n` with all 8 languages, `version`, `enabled`, `order`, `routes`, `ui_script`, `backend`).
- `plugins/<id>/config.json` — plugin-specific defaults (if `http-daemon`).
- `plugins/<id>/cmd/<id>-plugin/main.go` — Go backend using `valetudo-plugins/sdk/go` (`RunPluginUnixServer`, `ValetudoClient`, `WriteJSON`, `WriteError`, `ValidateSafeFileInDir`, `NewCatalog`, `RequestLang`, `LocalizeError`). NEVER duplicate proxy, auth, or port logic!
- `plugins/<id>/cmd/<id>-plugin/main_test.go` — unit test calling `sdk.ValidateCatalog(..., sdk.SupportedLangs)` to verify 8-language backend catalog completeness.
- `plugins/<id>/internal/...` + `*_test.go` — pure logic & unit tests (if complex logic exists).
- `plugins/<id>/scripts/*.sh` — only if OS-level operations are needed (`#!/bin/bash`, `set -euo pipefail`, `LF` endings, no `pidof`, safe `rrwatchdoge` handling).
- `plugins/<id>/ui/ui.js` — thin UI module registering translations via `SDK.i18n.use("<id>", { en, pl, de, es, fr, zh, ko, ja })`, mounting via `SDK.registerPanel(...)`, and calling `/plugins/<id>/api/*`. NEVER inject custom `<style>` tags unless strictly impossible via `sdk.css` (prefer extending `sdk/ui/sdk.css` instead!).

## Step 4: Verification Checklist

Before replying to the user:
1. Verify `plugin.json` has `backend.binary` matching `cmd/<binary>/main.go` (e.g. `<id>-plugin`) and complete `i18n` entries for all 8 languages (`en`, `pl`, `de`, `es`, `fr`, `zh`, `ko`, `ja`).
2. Verify every API endpoint called in `ui/ui.js` (`/plugins/<id>/api/...`) matches `mux.HandleFunc("/api/...", ...)` in `main.go`.
3. Verify all UI strings and backend API errors/reports are localized in all 8 languages (`en`, `pl`, `de`, `es`, `fr`, `zh`, `ko`, `ja`) using `{named}` placeholders, and add the plugin to `TestBundledPluginManifestsHaveAllSupportedLanguages` & `TestFrontendJSTranslationCatalogsCompleteness` in `manager/cmd/valetudo-plugin-host/main_test.go`.
4. Verify zero unused Go imports and zero external Go dependencies.
5. Verify all Linux files (`.sh`, `.json`, `.js`, `.go`) use `LF` line endings.
6. Run `go test ./...` / `.\tools\build.ps1 -Target all` (via local Go or Docker `golang:1.22-alpine`); if neither is available, state honestly and provide the exact build/deploy commands:
   - Single plugin build: `.\tools\build.ps1 -Target <id>`
   - Full bundle build: `.\tools\build.ps1 -Target all`
   - Deploy via `scp -O -r .\dist\plugin-<id> root@<IP>:/tmp/plugin-install` and `/tmp/plugin-install/install-plugin.sh`.
