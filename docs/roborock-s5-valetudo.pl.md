# Referencja techniczna: Roborock S5 + Valetudo

🌐 [English](./roborock-s5-valetudo.md) | **Polski**

## Urządzenie i system
- **Model:** Roborock S5 (`roborock.vacuum.s5`)
- **Firmware:** `ROBOROCK_VERSION=3.5.8_002034`
- **Architektura / kernel:** `armv7l`, Linux `3.4.39`, Ubuntu 14.04.3 LTS
- **RAM:** ~510 MB
- **Dostępne narzędzia:** `bash`, `sh`, `busybox`, `tar`, `gzip`, `curl`, `wget`, `iptables`, `start-stop-daemon`, Upstart (`initctl`/`stop`). Brak `python`, `node`, `nginx`, `pidof`.
- **Skrypty startowe:** `/etc/init/S11valetudo`, `/etc/init/S12oucher` oraz dynamiczny `/etc/init/S<NN>valetudo-plugins`.

## Pliki mapy w `/mnt/data/rockrobo/`
- `last_map` — aktywna surowa siatka SLAM (aktualizowana również przy odkurzaniu strefowym, zawiera nowo zeskanowane obszary `floor`).
- `PersistData_1.data` — aktywny plik protobuf (`robopersist.PersistData`) z podziałem na pokoje (segmenty), wirtualnymi ścianami i strefami zakazanymi.
- `appproxy.map` — buforowana mapa `RRMap` używana przez `AppProxy`.
- `user_map0..3` i `PersistData_2..5.data` — sloty snapshotów odzyskiwania firmware (`MapSnapshotCapability`).
- `robot.db` — baza SQLite `AppProxy` (historia sprzątań oraz mapowanie nazw pokoi `get_room_mapping`).
- `ChargerPos.data`, `StartPos.data`, `slam_info.cfg`, `Rotater.cfg` — pozycja stacji/startu oraz metadane orientacji SLAM.
- **Krytyczne przed modyfikacją `/mnt/data/rockrobo/`:** zatrzymaj `/etc/init/rrwatchdoge.conf` (`initctl stop rrwatchdoge` / `stop rrwatchdoge`), poczekaj aż znikną `RoboController`/`AppProxy` (`ps w | grep -Eq '[R]oboController|[A]ppProxy'`, awaryjnie `killall -9`), wprowadź zmiany, wykonaj `sync` i restart.

## Valetudo (`2026.05.0`)
- Binarka: `/usr/local/bin/valetudo`
- Konfiguracja: `/mnt/data/valetudo_config.json` (`webserver.port` przeniesiony z `80` na wolny port wewnętrzny, np. `8080`)
- Główne endpointy REST używane przez pluginy:
  - `GET /api/v2/valetudo/version` — kontrola dostępności i weryfikacja Basic Auth
  - `GET /api/v2/robot/state/attributes` — status robota (`StatusStateAttribute`: `docked`, `idle`, `cleaning`, `paused`, ...)
  - `GET /api/v2/robot/state/map` — bieżąca mapa (RLE `compressedPixels` w przestrzeni pikseli `0..1023`, `pixelSize = 5` cm/px)
  - `PUT /api/v2/robot/capabilities/QuirksCapability` — m.in. `MANUAL_MAP_SEGMENT_TRIGGER` (`id: "3e467ac1-7d14-4e66-b09b-8d0554a3194e"`, `value: "trigger"`)
  - `PUT /api/v2/robot/capabilities/MapSegmentEditCapability` — `split_segment` / `join_segments` (współrzędne w cm: `pixel * pixelSize`)
  - `PUT /api/v2/robot/capabilities/MapSegmentRenameCapability` — `rename_segment`
  - `GET/PUT /api/v2/robot/capabilities/CombinedVirtualRestrictionsCapability` — wirtualne ściany i strefy zakazane
- Frontend: React + MUI v5 (`IBM Plex Sans`, `fontSize: 15`), kontener `<PaperContainer>` (`.MuiPaper-root`) + `<ListMenu>` (`ul.MuiList-root`), routing oparty o `window.location.hash`.
