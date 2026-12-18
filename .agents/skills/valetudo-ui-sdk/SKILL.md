---
name: valetudo-ui-sdk
description: >-
  Guide for building and evolving consistent Valetudo MUI-matched plugin UIs
  using sdk/ui/sdk.js and sdk/ui/sdk.css. Use when editing plugin UIs or adding
  new shared UI components/behaviors.
---

# Valetudo UI SDK Guide

All plugin UIs share a single stylesheet (`sdk/ui/sdk.css`) and runtime (`sdk/ui/sdk.js`) exposed on `window.ValetudoPluginsSDK`.

## Core Principles
0. **Visualize → Approve → Implement:** Before introducing a new panel, a new shared SDK component, or any significant layout/UX change, first create an interactive HTML visualization artifact (using the built-in `generative_ui` skill) and wait for the user's explicit approval before modifying code.
1. **Never inject per-plugin `<style>` tags** — if a new visual primitive is needed (e.g., table, toggle switch, code viewer, step wizard), add it cleanly to `sdk/ui/sdk.css` and `sdk/ui/sdk.js` so all plugins benefit identically.
2. **Never create per-plugin `MutationObserver` or hash listeners** — `SDK.registerPanel` manages exact route matching, deterministic ordering (`order`), and MUI theme syncing for every panel.
3. **Mobile-first button safety** — always use `SDK.ui.button(...)` (which enforces `flex-shrink: 0; min-width: max-content; white-space: nowrap;`) and keep text inside `SDK.ui.row` / `SDK.ui.stackRow` (which use `overflow-wrap: anywhere`).
4. **Uniform backup control:** Any backup / restore / delete workflow MUST use `SDK.ui.backupControl({ mode: "single" | "multi", ... })` so every plugin shares the exact same 3-button layout (Create / Restore / Delete — automatically localized by `SDK.i18n`), colors, and status/dropdown slot.
5. **Mandatory 8-language i18n (`en`, `pl`, `de`, `es`, `fr`, `zh`, `ko`, `ja`):** Never hardcode user-visible strings in `sdk.js`, `manager-ui.js`, or any plugin's `ui.js`. Register translations via `SDK.i18n.use("<namespace>", { en, pl, de, es, fr, zh, ko, ja })` using `{named}` placeholders (no mid-sentence concatenation) so every UI change works automatically across all 8 languages with browser detection and `en` fallback. See the `valetudo-i18n` skill for the full checklist.
6. **Uniform feedback:**
   - Start long operations with `ctx.setProgress(null, "...")` (or `0..100` for determinate progress).
   - Always clear progress in `.finally(() => ctx.clearProgress())`.
   - Use `ctx.setStatus(msg, type, reportLines)` for persistent inline feedback and `SDK.notify(msg, type)` for brief toast confirmation.
   - Use `SDK.confirm(title, msg)` before any destructive, overwriting, or rebooting action.
   - Use `SDK.pollUntilOnline(ctx)` whenever an action reboots the vacuum.

## Common Valetudo 2026.05.0 Routes (with `PaperContainer` + `ListMenu`)
- `#/options/map_management` — Map Management (used by `map-resegment` order `10` and `map-backup` order `20`)
- `#/options/valetudo` — Valetudo Options (used by `valetudo-plugins-manager` order `50`)
- `#/options/connectivity` — Connectivity Options
- `#/robot/settings` — Robot Settings
- `#/robot/consumables` — Consumables
- `#/valetudo/system_information` — System Information
- `#/valetudo/about` — About Valetudo
