---
name: deploy-roborock
description: >-
  Build, test, transfer (scp -O), install, and verify the valetudo-plugins host
  or individual plugins on Roborock S5. Use when the user asks how to build,
  deploy, update, migrate, or troubleshoot plugins on their vacuum.
---

# Deploy to Roborock S5

## 1. Build (Windows PowerShell, from repository root)

Full bundle (host manager + SDK + all plugins):
```powershell
.\tools\build.ps1 -Target all
```

Single plugin update (faster when host manager is already installed):
```powershell
.\tools\build.ps1 -Target <plugin-id>
```

## 2. Transfer via SCP (note `-O` flag for legacy Roborock S5 Dropbear/OpenSSH)

Full bundle:
```powershell
scp -O -r .\dist\bundle root@<ROBOT_IP>:/tmp/valetudo-plugins-install
```

Single plugin:
```powershell
scp -O -r .\dist\plugin-<plugin-id> root@<ROBOT_IP>:/tmp/plugin-install
```

## 3. Install over SSH

Full install (also cleanly migrates off legacy standalone `S13mapbackup` / `S14mapresegment` while keeping all backups and snapshots):
```sh
ssh root@<ROBOT_IP>
chmod +x /tmp/valetudo-plugins-install/install.sh
/tmp/valetudo-plugins-install/install.sh
rm -rf /tmp/valetudo-plugins-install
```

Single plugin install/update:
```sh
ssh root@<ROBOT_IP>
chmod +x /tmp/plugin-install/install-plugin.sh
/tmp/plugin-install/install-plugin.sh
rm -rf /tmp/plugin-install
```

## 4. Verification & Troubleshooting

```sh
ls -la /etc/init/S*
wget -qO- http://127.0.0.1/plugins-manager/api/health; echo ""
tail -n 50 /tmp/valetudo-plugins-host.log
ls -la /tmp/valetudo-plugins/
```
- UI Plugin Manager is available in Valetudo under **Options → Valetudo** (`#/options/valetudo`).
- Map plugins are available under **Options → Map Management** (`#/options/map_management`).
