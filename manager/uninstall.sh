#!/bin/bash
set -euo pipefail
shopt -s nullglob

ROOT_DST="/mnt/data/valetudo-plugins"
BIN="$ROOT_DST/manager/valetudo-plugin-host"
VALETUDO_CFG="/mnt/data/valetudo_config.json"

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

for old_init in /etc/init/S[0-9][0-9]valetudo-plugins; do
    if [ -e "$old_init" ]; then
        echo "==> Stopping and removing $old_init"
        [ -x "$old_init" ] && "$old_init" stop || true
        rm -f "$old_init"
    fi
done
sleep 1

VALETUDO_INIT="$(find_init_by_suffix valetudo || true)"
if [ -z "$VALETUDO_INIT" ] && [ -e "/etc/init/S11valetudo" ]; then
    VALETUDO_INIT="/etc/init/S11valetudo"
fi

if [ -f "$VALETUDO_CFG" ] && [ -x "$BIN" ]; then
    echo "==> Restoring Valetudo webserver port to 80 in $VALETUDO_CFG"
    if [ -n "$VALETUDO_INIT" ] && [ -x "$VALETUDO_INIT" ]; then
        "$VALETUDO_INIT" stop || true
        sleep 1
    fi
    "$BIN" -patch-valetudo-config "$VALETUDO_CFG" -port 80
    if [ -n "$VALETUDO_INIT" ] && [ -x "$VALETUDO_INIT" ]; then
        "$VALETUDO_INIT" start
    fi
fi

echo "==> Uninstalled valetudo-plugins host service."
echo "    User backups and snapshots were preserved."
