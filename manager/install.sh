#!/bin/bash
set -euo pipefail
shopt -s nullglob

SRC_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DST="/mnt/data/valetudo-plugins"
MANAGER_DST="$ROOT_DST/manager"
SDK_DST="$ROOT_DST/sdk/ui"
PLUGINS_DST="$ROOT_DST/plugins"
DATA_DST="$ROOT_DST/data"
VALETUDO_CFG="/mnt/data/valetudo_config.json"
BIN="$MANAGER_DST/valetudo-plugin-host"

find_init_by_suffix() {
    local suffix="$1"
    local f
    for f in /etc/init/S[0-9][0-9]"$suffix"; do
        if [ -e "$f" ]; then
            echo "$f"
            return 0
        fi
    done
    return 1
}

extract_init_num() {
    local base
    base="$(basename "$1")"
    echo $((10#${base:1:2}))
}

choose_next_init_num() {
    local min_after="$1"
    local max_num="$min_after"
    local f base num

    for f in /etc/init/S[0-9][0-9]*; do
        [ -e "$f" ] || continue
        base="$(basename "$f")"
        num=$((10#${base:1:2}))
        if [ "$num" -gt "$max_num" ]; then
            max_num="$num"
        fi
    done

    if [ "$max_num" -lt 99 ]; then
        printf '%02d\n' $((max_num + 1))
        return 0
    fi

    local candidate=$((min_after + 1))
    while [ "$candidate" -le 99 ]; do
        local prefix
        prefix="$(printf '/etc/init/S%02d' "$candidate")"
        local matches=( ${prefix}* )
        if [ ${#matches[@]} -eq 0 ]; then
            printf '%02d\n' "$candidate"
            return 0
        fi
        candidate=$((candidate + 1))
    done

    echo "99"
}

migrate_data_dir() {
    local src="$1"
    local dst="$2"
    if [ -d "$src" ]; then
        mkdir -p "$dst"
        local copied=0
        local f base
        for f in "$src"/*; do
            [ -f "$f" ] || continue
            base="$(basename "$f")"
            if [ ! -e "$dst/$base" ]; then
                cp "$f" "$dst/$base"
                copied=$((copied + 1))
            fi
        done
        if [ "$copied" -gt 0 ]; then
            echo "==> Migrated $copied file(s): $src -> $dst"
        fi
    fi
}

echo "==> Installing valetudo-plugins unified host into $ROOT_DST"
mkdir -p "$MANAGER_DST" "$SDK_DST" "$PLUGINS_DST" "$DATA_DST"

# Non-destructively copy any existing legacy backups/snapshots into the unified data directory
migrate_data_dir "/mnt/data/map-backup/backups" "$DATA_DST/map-backup/backups"
migrate_data_dir "/mnt/data/map-resegment/snapshots" "$DATA_DST/map-resegment/snapshots"
migrate_data_dir "/mnt/data/map-resegment/safety-backups" "$DATA_DST/map-resegment/safety-backups"

# Stop any previous unified host init script
for old_init in /etc/init/S[0-9][0-9]valetudo-plugins; do
    if [ -e "$old_init" ]; then
        echo "==> Stopping previous host service: $old_init"
        [ -x "$old_init" ] && "$old_init" stop || true
        rm -f "$old_init"
    fi
done

# Migrate cleanly from legacy standalone proxies if present (user data in /mnt/data/map-* is preserved)
for legacy_init in /etc/init/S[0-9][0-9]mapresegment /etc/init/S[0-9][0-9]mapbackup; do
    if [ -e "$legacy_init" ]; then
        echo "==> Disabling legacy standalone proxy service: $legacy_init (data preserved)"
        [ -x "$legacy_init" ] && "$legacy_init" stop || true
        rm -f "$legacy_init"
    fi
done
sleep 1

# Install manager & SDK files if running from a staging bundle directory
if [ "$SRC_DIR" != "$ROOT_DST" ]; then
    cp "$SRC_DIR/manager/valetudo-plugin-host" "$BIN"
    cp "$SRC_DIR/manager/manager-ui.js" "$MANAGER_DST/manager-ui.js"
    cp "$SRC_DIR/manager/valetudo-plugins.init" "$MANAGER_DST/valetudo-plugins.init"
    cp "$SRC_DIR/install.sh" "$ROOT_DST/install.sh"
    cp "$SRC_DIR/uninstall.sh" "$ROOT_DST/uninstall.sh"

    if [ ! -f "$MANAGER_DST/config.json" ]; then
        cp "$SRC_DIR/manager/config.json" "$MANAGER_DST/config.json"
    else
        echo "==> Preserving existing $MANAGER_DST/config.json"
    fi

    cp "$SRC_DIR/sdk/ui/sdk.css" "$SDK_DST/sdk.css"
    cp "$SRC_DIR/sdk/ui/sdk.js" "$SDK_DST/sdk.js"

    # Copy all bundled plugins (preserving each plugin's config.json if already present)
    if [ -d "$SRC_DIR/plugins" ]; then
        for pdir in "$SRC_DIR/plugins"/*; do
            [ -d "$pdir" ] || continue
            pid="$(basename "$pdir")"
            case "$pid" in
                _*|.*) continue ;;
            esac
            echo "==> Installing plugin: $pid"
            dst="$PLUGINS_DST/$pid"
            mkdir -p "$dst"
            for item in "$pdir"/*; do
                [ -e "$item" ] || continue
                name="$(basename "$item")"
                if [ "$name" = "config.json" ] && [ -f "$dst/config.json" ]; then
                    echo "    Preserving existing $dst/config.json"
                    continue
                fi
                cp -r "$item" "$dst/"
            done
            find "$dst" -type f \( -name "*.sh" -o -name "*-plugin" \) -exec chmod 755 {} \;
        done
    fi
fi

chmod 755 "$BIN" "$MANAGER_DST/valetudo-plugins.init" "$ROOT_DST/install.sh" "$ROOT_DST/uninstall.sh"
chmod 644 "$MANAGER_DST/manager-ui.js" "$MANAGER_DST/config.json" "$SDK_DST/sdk.css" "$SDK_DST/sdk.js"

VALETUDO_INIT="$(find_init_by_suffix valetudo || true)"
if [ -z "$VALETUDO_INIT" ] && [ -e "/etc/init/S11valetudo" ]; then
    VALETUDO_INIT="/etc/init/S11valetudo"
fi

MIN_AFTER=12
if [ -n "$VALETUDO_INIT" ]; then
    V_NUM="$(extract_init_num "$VALETUDO_INIT")"
    if [ "$V_NUM" -gt "$MIN_AFTER" ]; then
        MIN_AFTER="$V_NUM"
    fi
fi

INIT_NUM="$(choose_next_init_num "$MIN_AFTER")"
INIT_DST="/etc/init/S${INIT_NUM}valetudo-plugins"
echo "==> Installing dynamic init script: $INIT_DST"
cp "$MANAGER_DST/valetudo-plugins.init" "$INIT_DST"
chmod 755 "$INIT_DST"

# Ensure Valetudo runs on an internal free port (not 80)
VALETUDO_PORT="8080"
if [ -f "$VALETUDO_CFG" ]; then
    VALETUDO_PORT="$("$BIN" -get-valetudo-port "$VALETUDO_CFG")"
    if [ "$VALETUDO_PORT" = "80" ]; then
        echo "==> Moving Valetudo webserver off port 80 to a free internal port"
        if [ -n "$VALETUDO_INIT" ] && [ -x "$VALETUDO_INIT" ]; then
            "$VALETUDO_INIT" stop || true
            sleep 1
        fi
        VALETUDO_PORT="$("$BIN" -find-free-port -start 8080 -end 8199 -exclude "8079")"
        "$BIN" -patch-valetudo-config "$VALETUDO_CFG" -port "$VALETUDO_PORT"
        if [ -n "$VALETUDO_INIT" ] && [ -x "$VALETUDO_INIT" ]; then
            "$VALETUDO_INIT" start
            sleep 1
        fi
    else
        echo "==> Valetudo webserver already runs on port $VALETUDO_PORT"
    fi
fi

# Prefer port 80 for unified host, fallback to next free port if 80 is occupied
if "$BIN" -find-free-port -start 80 -end 80 >/dev/null 2>&1; then
    LISTEN_PORT="80"
    LISTEN_ADDR=":80"
else
    LISTEN_PORT="$("$BIN" -find-free-port -start 8081 -end 8199 -exclude "${VALETUDO_PORT},8079")"
    LISTEN_ADDR=":${LISTEN_PORT}"
    echo "WARNING: Port 80 is occupied; valetudo-plugin-host will listen on $LISTEN_ADDR"
fi

"$BIN" -patch-host-listen "$MANAGER_DST/config.json" -listen "$LISTEN_ADDR"
"$BIN" -patch-host-upstream "$MANAGER_DST/config.json" -upstream "http://127.0.0.1:${VALETUDO_PORT}"

echo "==> Starting $INIT_DST ($LISTEN_ADDR -> http://127.0.0.1:${VALETUDO_PORT})"
"$INIT_DST" start

sleep 2
if command -v wget >/dev/null 2>&1; then
    if wget -qO- "http://127.0.0.1:${LISTEN_PORT}/plugins-manager/api/health"; then
        echo ""
        echo "==> Installation successful! (init: $INIT_DST, listen: $LISTEN_ADDR)"
    else
        echo "WARNING: Health check failed. Inspect /tmp/valetudo-plugins-host.log"
    fi
fi
