# Technical Reference: Roborock S5 + Valetudo

🌐 **English** | [Polski](./roborock-s5-valetudo.pl.md)

## Device & OS Environment
- **Model:** Roborock S5 (`roborock.vacuum.s5`)
- **Firmware:** `ROBOROCK_VERSION=3.5.8_002034`
- **Architecture / Kernel:** `armv7l`, Linux `3.4.39`, Ubuntu 14.04.3 LTS
- **RAM:** ~510 MB
- **Available tools:** `bash`, `sh`, `busybox`, `tar`, `gzip`, `curl`, `wget`, `iptables`, `start-stop-daemon`, Upstart (`initctl`/`stop`). No `python`, `node`, `nginx`, or `pidof`.
- **Init scripts:** `/etc/init/S11valetudo`, `/etc/init/S12oucher`, plus dynamically numbered `/etc/init/S<NN>valetudo-plugins`.

## Map Files in `/mnt/data/rockrobo/`
- `last_map` — active raw SLAM grid (also updated during zone cleaning, storing newly discovered unsegmented `floor` areas).
- `PersistData_1.data` — active protobuf (`robopersist.PersistData`) holding room segmentation, virtual walls, and restricted zones.
- `appproxy.map` — cached `RRMap` used by `AppProxy`.
- `user_map0..3` & `PersistData_2..5.data` — firmware map recovery snapshot slots (`MapSnapshotCapability`).
- `robot.db` — `AppProxy` SQLite database (cleaning history and `get_room_mapping` room names).
- `ChargerPos.data`, `StartPos.data`, `slam_info.cfg`, `Rotater.cfg` — dock/start coordinates and SLAM orientation metadata.
- **Critical before mutating `/mnt/data/rockrobo/`:** stop `/etc/init/rrwatchdoge.conf` (`initctl stop rrwatchdoge` / `stop rrwatchdoge`), wait until `RoboController`/`AppProxy` exit (`ps w | grep -Eq '[R]oboController|[A]ppProxy'`, fallback `killall -9`), apply file changes, call `sync`, and reboot.

## Valetudo (`2026.05.0`)
- Binary: `/usr/local/bin/valetudo`
- Config: `/mnt/data/valetudo_config.json` (`webserver.port` moved from `80` to a free internal port such as `8080`)
- Primary REST endpoints used by plugins:
  - `GET /api/v2/valetudo/version` — health & Basic Auth verification
  - `GET /api/v2/robot/state/attributes` — robot status (`StatusStateAttribute`: `docked`, `idle`, `cleaning`, `paused`, ...)
  - `GET /api/v2/robot/state/map` — current map (RLE `compressedPixels` in `0..1023` pixel space, `pixelSize = 5` cm/px)
  - `PUT /api/v2/robot/capabilities/QuirksCapability` — e.g. `MANUAL_MAP_SEGMENT_TRIGGER` (`id: "3e467ac1-7d14-4e66-b09b-8d0554a3194e"`, `value: "trigger"`)
  - `PUT /api/v2/robot/capabilities/MapSegmentEditCapability` — `split_segment` / `join_segments` (Valetudo cm coordinates: `pixel * pixelSize`)
  - `PUT /api/v2/robot/capabilities/MapSegmentRenameCapability` — `rename_segment`
  - `GET/PUT /api/v2/robot/capabilities/CombinedVirtualRestrictionsCapability` — virtual walls and restricted zones
- Frontend: React + MUI v5 (`IBM Plex Sans`, `fontSize: 15`), `<PaperContainer>` (`.MuiPaper-root`) + `<ListMenu>` (`ul.MuiList-root`), hash routing (`window.location.hash`).
