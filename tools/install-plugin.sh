#!/bin/bash
set -euo pipefail
shopt -s nullglob

SRC_DIR="$(cd "$(dirname "$0")" && pwd)"
PLUGINS_DST="/mnt/data/valetudo-plugins/plugins"

if [ ! -d "$PLUGINS_DST" ]; then
    echo "ERROR: $PLUGINS_DST not found. Install the valetudo-plugins host manager first." >&2
    exit 1
fi

for pdir in "$SRC_DIR"/*; do
    [ -d "$pdir" ] || continue
    [ -f "$pdir/plugin.json" ] || continue
    pid="$(basename "$pdir")"
    dst="$PLUGINS_DST/$pid"
    echo "==> Installing/updating plugin '$pid' into $dst"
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

# Restart host cleanly so updated binaries start fresh
for host_init in /etc/init/S[0-9][0-9]valetudo-plugins; do
    if [ -x "$host_init" ]; then
        echo "==> Restarting $host_init"
        "$host_init" restart
        break
    fi
done

echo "==> Done! Refresh Valetudo in your browser."
