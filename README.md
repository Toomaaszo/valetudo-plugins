# Valetudo Plugins (Roborock S5)

🌐 **English** | [Polski](./README.pl.md)

A modular plugin platform for rooted **Roborock S5** vacuums (firmware `3.5.8_002034`) running **Valetudo** (`2026.05.0`).

It provides a single lightweight reverse-proxy host (with a built-in Plugins Manager panel inside Valetudo's UI), a shared Go backend SDK and MUI-matched frontend UI SDK, and two ready-to-use map management plugins.

---

## Key Features

### 1. Unified Host & Plugins Manager (`manager/`)
- **Single proxy process** listening on `:80` → Valetudo (moved to a free internal port, e.g. `8080`), started automatically via a dynamically numbered `/etc/init/S<NN>valetudo-plugins` script.
- **Zero port conflicts** — backend plugins communicate with the host over Unix domain sockets (`/var/run/valetudo-plugins/<id>.sock`).
- **Built-in UI Manager** (*Options → Valetudo*, `#/options/valetudo`) — inspect installed plugins, monitor status, and enable/disable plugins live without rebooting the vacuum.
- **Centralized authentication** — the host verifies Valetudo Basic Auth before forwarding requests to plugin APIs.

### 2. Included Plugins (`plugins/`)
- **`map-backup` (Map Backup & Restore)** — multi-version 1:1 full map archive (`last_map`, `user_map*`, `PersistData*`, `appproxy.map`, `ChargerPos.data`, `StartPos.data`, `slam_info.cfg`, `Rotater.cfg`, `robot.db`): create, restore (safely stopping `rrwatchdoge` and rebooting), and delete backups from *Options → Map Management*.
- **`map-resegment` (Zone Resegmentation & Room Transfer)** — re-segment rooms after zone cleaning discovers new unsegmented floor areas without running a full house clean:
  1. Create a 1-slot working segmentation backup (`PersistData_1.data`, `appproxy.map`, `robot.db` + room layout snapshot) without touching `last_map`.
  2. Clear the active room segmentation while preserving newly scanned areas in `last_map`, then reboot.
  3. Trigger `manual_segment_map` on the resulting blue map.
  4. Automatically restore previous rooms (`split_segment`, `join_segments`, room names, virtual walls, and restricted zones) while keeping newly discovered areas.

### 3. Shared SDK (`sdk/`)
- **`sdk/ui`** (`window.ValetudoPluginsSDK`) — automatic Valetudo light/dark MUI theme matching, automatic browser-language i18n (`en`, `pl`, `de`, `es`, `fr`, `zh`, `ko`, `ja` with automatic fallback to `en`), deterministic panel mounting by `order`, shared `backupControl` widget (`single`/`multi`), progress bars, toast notifications, confirmation modals, and reboot/online polling.
- **`sdk/go`** — Unix socket plugin server, Valetudo REST API client, `Accept-Language` i18n catalog & localized error helpers (`i18n.go`), safe `/mnt/data/rockrobo` archive/restore/remove helpers (`rockrobo.go`), atomic JSON writes, and path-traversal validation.

---

## Repository Structure

```text
valetudo-plugins/
├── go.mod                 # Go module (zero external dependencies)
├── LICENSE                # MIT License
├── README.md              # English documentation
├── README.pl.md           # Polish documentation
├── sdk/
│   ├── go/                # Shared Go backend SDK
│   └── ui/                # Shared frontend UI SDK (sdk.js + sdk.css)
├── manager/               # Host proxy, Plugins Manager UI, install.sh / uninstall.sh
├── plugins/
│   ├── map-backup/        # Full 1:1 map backup & restore
│   ├── map-resegment/     # Zone re-segmentation & room transfer
│   └── _template/         # Starter template for new plugins
├── tools/                 # Unified build scripts (build.ps1 / build.sh) & single-plugin installer
└── docs/                  # Roborock S5 / Valetudo technical reference
```

---

## Requirements

- **For building:** Go `1.22+` **or** Docker (`golang:1.22-alpine` is used automatically by the scripts in `tools/`).
- **On the vacuum:** Rooted Roborock S5 (`armv7l`) running Valetudo `2026.05.0` with SSH/SCP access.

---

## Build & Installation

### 1. Build the Full Bundle (Host + SDK + All Plugins)

Windows PowerShell (from repository root):
```powershell
.\tools\build.ps1 -Target all
```

Linux / macOS:
```bash
./tools/build.sh all
```

### 2. Copy & Install on the Vacuum

```powershell
scp -O -r .\dist\bundle root@<ROBOT_IP>:/tmp/valetudo-plugins-install
ssh root@<ROBOT_IP>
```
*(The `-O` flag is required on Roborock S5 due to its legacy SSH server without SFTP).*

Inside SSH on the vacuum:
```sh
chmod +x /tmp/valetudo-plugins-install/install.sh
/tmp/valetudo-plugins-install/install.sh
rm -rf /tmp/valetudo-plugins-install
```

The installer deploys everything into `/mnt/data/valetudo-plugins/` (which survives firmware updates on `/mnt/data`), installs a dynamic `/etc/init/S<NN>valetudo-plugins` init script, and starts the host.

### 3. Update or Install a Single Plugin

```powershell
.\tools\build.ps1 -Target map-resegment
scp -O -r .\dist\plugin-map-resegment root@<ROBOT_IP>:/tmp/plugin-install
```
Inside SSH:
```sh
chmod +x /tmp/plugin-install/install-plugin.sh
/tmp/plugin-install/install-plugin.sh
rm -rf /tmp/plugin-install
```

### 4. Uninstall

```sh
/mnt/data/valetudo-plugins/uninstall.sh
```
Stops and removes the host init service and restores Valetudo back to port `80` (preserving your backups and data in `/mnt/data/valetudo-plugins/data/`).

---

## Creating Your Own Plugin

1. Copy `plugins/_template/` to `plugins/<your-plugin>/`.
2. Fill in `plugin.json` (`id`, `name`, `description`, optional `i18n`, `routes`, `order`, `backend`).
3. Implement the backend in `cmd/<your-plugin>-plugin/main.go` using `valetudo-plugins/sdk/go` (or set `"backend": { "type": "none" }` for a pure frontend plugin).
4. Register your translations with `window.ValetudoPluginsSDK.i18n.use(...)` and your UI panel in `ui/ui.js` using `window.ValetudoPluginsSDK.registerPanel(...)`.
5. Build a standalone plugin bundle with `.\tools\build.ps1 -Target <your-plugin>`.

---

## Disclaimer

This is an unofficial, independent open-source project and is not affiliated with Valetudo or Roborock. Use at your own risk on rooted devices.

## License

Released under the [MIT License](./LICENSE). Copyright (c) 2026 [Toomaaszo](https://github.com/Toomaaszo).
