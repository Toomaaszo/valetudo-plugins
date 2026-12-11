# Valetudo Plugins (Roborock S5)

🌐 [English](./README.md) | **Polski**

Modułowa platforma rozszerzeń dla zrootowanych odkurzaczy **Roborock S5** (firmware `3.5.8_002034`) z **Valetudo** (`2026.05.0`).

Zapewnia jednego lekkiego hosta proxy (z wbudowanym menedżerem włączania/wyłączania pluginów w UI Valetudo), wspólny SDK backendowy (Go) i frontendowy (UI dopasowane 1:1 do MUI Valetudo) oraz dwa gotowe pluginy do zarządzania mapą.

---

## Najważniejsze funkcje

### 1. Zunifikowany Host i Plugins Manager (`manager/`)
- **Jeden proces proxy** na porcie `:80` → Valetudo (przenoszone na wolny port wewnętrzny, np. `8080`), uruchamiany automatycznie przez dynamicznie dobrany skrypt `/etc/init/S<NN>valetudo-plugins`.
- **Brak konfliktów portów** — pluginy z własnym backendem komunikują się z hostem przez gniazda Unix (`/var/run/valetudo-plugins/<id>.sock`).
- **Panel zarządzania w Valetudo** (*Options → Valetudo*, `#/options/valetudo`) — podgląd zainstalowanych pluginów, status działania oraz włączanie/wyłączanie bez restartu odkurzacza.
- **Wspólna autoryzacja** — host weryfikuje Basic Auth Valetudo przed przekazaniem zapytań do API pluginów.

### 2. Wbudowane pluginy (`plugins/`)
- **`map-backup` (Map Backup & Restore)** — wielowersyjne archiwum pełnej mapy 1:1 (`last_map`, `user_map*`, `PersistData*`, `appproxy.map`, `ChargerPos.data`, `StartPos.data`, `slam_info.cfg`, `Rotater.cfg`, `robot.db`): tworzenie, przywracanie (z bezpiecznym zatrzymaniem `rrwatchdoge` i restartem) oraz usuwanie kopii z poziomu *Options → Map Management*.
- **`map-resegment` (Zone Resegmentation & Room Transfer)** — ponowne dzielenie mapy na pokoje po odkurzaniu strefowym bez potrzeby pełnego sprzątania domu:
  1. Zapis 1-slotowej kopii roboczej podziału (`PersistData_1.data`, `appproxy.map`, `robot.db` + układ pokoi) bez ruszania `last_map`.
  2. Usunięcie aktywnego podziału z zachowaniem nowo zeskanowanych obszarów w `last_map` i restart.
  3. Wyzwolenie `manual_segment_map` na niebieskiej mapie.
  4. Automatyczne przywrócenie zapisanych pokoi (podziały `split_segment`, łączenia `join_segments`, nazwy, wirtualne ściany i strefy zakazane) z pozostawieniem nowo odkrytych obszarów.

### 3. Wspólny SDK (`sdk/`)
- **`sdk/ui`** (`window.ValetudoPluginsSDK`) — automatyczne dopasowanie do motywu jasnego/ciemnego Valetudo, automatyczne tłumaczenia na podstawie języka przeglądarki (`en`, `pl`, `de`, `es`, `fr`, `zh`, `ko`, `ja` z fallbackiem do `en`), deterministyczne montowanie paneli, wspólna kontrolka `backupControl` (`single`/`multi`), paski postępu, powiadomienia toast, okna potwierdzenia oraz oczekiwanie na powrót robota po restarcie.
- **`sdk/go`** — serwer Unix socket, klient REST API Valetudo, obsługa tłumaczeń `Accept-Language` (`i18n.go`), bezpieczne operacje na plikach `/mnt/data/rockrobo` (`rockrobo.go`), atomowy zapis JSON i walidacja ścieżek.

---

## Struktura repozytorium

```text
valetudo-plugins/
├── go.mod                 # Moduł Go (zero zewnętrznych zależności)
├── LICENSE                # Licencja MIT
├── README.md              # Dokumentacja (EN)
├── README.pl.md           # Dokumentacja (PL)
├── sdk/
│   ├── go/                # Wspólna biblioteka backendowa Go
│   └── ui/                # Wspólny silnik UI (sdk.js + sdk.css)
├── manager/               # Host proxy, Plugins Manager UI, install.sh / uninstall.sh
├── plugins/
│   ├── map-backup/        # Pełne kopie zapasowe mapy 1:1
│   ├── map-resegment/     # Ponowny podział mapy po strefach i przywracanie pokoi
│   └── _template/         # Wzorcowy szablon nowego pluginu
├── tools/                 # Skrypty budujące (build.ps1 / build.sh) i instalator pojedynczego pluginu
└── docs/                  # Dokumentacja techniczna Roborock S5 / Valetudo
```

---

## Wymagania

- **Do kompilacji:** Go `1.22+` **albo** Docker (obraz `golang:1.22-alpine` używany automatycznie przez skrypty w `tools/`).
- **Na odkurzaczu:** zrootowany Roborock S5 (`armv7l`) z Valetudo `2026.05.0` oraz dostępem SSH/SCP.

---

## Budowanie i instalacja

### 1. Zbudowanie pełnej paczki (Host + SDK + wszystkie pluginy)

Windows PowerShell (z katalogu głównego repozytorium):
```powershell
.\tools\build.ps1 -Target all
```

Linux / macOS:
```bash
./tools/build.sh all
```

### 2. Przesłanie i instalacja na odkurzaczu

```powershell
scp -O -r .\dist\bundle root@<IP_ODKURZACZA>:/tmp/valetudo-plugins-install
ssh root@<IP_ODKURZACZA>
```
*(Flaga `-O` jest wymagana na Roborock S5 ze względu na starszy serwer SSH bez podsystemu SFTP).*

W sesji SSH na odkurzaczu:
```sh
chmod +x /tmp/valetudo-plugins-install/install.sh
/tmp/valetudo-plugins-install/install.sh
rm -rf /tmp/valetudo-plugins-install
```

Instalator umieszcza wszystkie pliki w `/mnt/data/valetudo-plugins/` (przetrwa aktualizacje firmware na partycji `/mnt/data`), konfiguruje dynamiczny skrypt `/etc/init/S<NN>valetudo-plugins` i uruchamia hosta.

### 3. Aktualizacja lub dodanie pojedynczego pluginu

```powershell
.\tools\build.ps1 -Target map-resegment
scp -O -r .\dist\plugin-map-resegment root@<IP_ODKURZACZA>:/tmp/plugin-install
```
W sesji SSH:
```sh
chmod +x /tmp/plugin-install/install-plugin.sh
/tmp/plugin-install/install-plugin.sh
rm -rf /tmp/plugin-install
```

### 4. Deinstalacja

```sh
/mnt/data/valetudo-plugins/uninstall.sh
```
Zatrzymuje i usuwa skrypt startowy hosta oraz przywraca Valetudo na port `80` (zachowując katalog z kopiami zapasowymi `/mnt/data/valetudo-plugins/data/`).

---

## Tworzenie własnego pluginu

1. Skopiuj `plugins/_template/` jako `plugins/<twoj-plugin>/`.
2. Uzupełnij manifest `plugin.json` (`id`, `name`, `description`, opcjonalnie `i18n`, `routes`, `order`, `backend`).
3. Zaimplementuj backend w `cmd/<twoj-plugin>-plugin/main.go` (korzystając z `valetudo-plugins/sdk/go`) lub ustaw `"backend": { "type": "none" }` dla pluginu czysto frontendowego.
4. Zarejestruj tłumaczenia przez `window.ValetudoPluginsSDK.i18n.use(...)` oraz panel w `ui/ui.js` przez `window.ValetudoPluginsSDK.registerPanel(...)`.
5. Zbuduj pojedynczą paczkę poleceniem `.\tools\build.ps1 -Target <twoj-plugin>`.

---

## Zastrzeżenie

To jest nieoficjalny, niezależny projekt open-source — niepowiązany z twórcami Valetudo ani firmą Roborock. Używasz oprogramowania na własne ryzyko na zrootowanym urządzeniu.

## Licencja

Projekt udostępniany na licencji [MIT](./LICENSE). Copyright (c) 2026 [Toomaaszo](https://github.com/Toomaaszo).
