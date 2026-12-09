#!/bin/bash
set -euo pipefail

TARGET="${1:-all}"
TOOLS_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(dirname "$TOOLS_DIR")"
DIST_DIR="$ROOT_DIR/dist"

run_go() {
    if command -v go >/dev/null 2>&1; then
        (cd "$ROOT_DIR" && "$@")
    else
        docker run --rm -v "$ROOT_DIR:/src" -w /src golang:1.22-alpine "$@"
    fi
}

build_arm_bin() {
    local pkg="$1"
    local rel_out="$2"
    mkdir -p "$(dirname "$ROOT_DIR/$rel_out")"
    if command -v go >/dev/null 2>&1; then
        (cd "$ROOT_DIR" && CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags="-s -w" -o "$ROOT_DIR/$rel_out" "$pkg")
    else
        docker run --rm -v "$ROOT_DIR:/src" -w /src golang:1.22-alpine \
            sh -c "CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags='-s -w' -o '/src/$rel_out' '$pkg'"
    fi
}

build_plugin() {
    local pid="$1"
    local dst="$2"
    local src="$ROOT_DIR/plugins/$pid"
    [ -f "$src/plugin.json" ] || { echo "Missing $src/plugin.json" >&2; exit 1; }

    mkdir -p "$dst"
    cp "$src/plugin.json" "$dst/plugin.json"
    [ -f "$src/config.json" ] && cp "$src/config.json" "$dst/config.json"
    [ -f "$src/ui/ui.js" ] && cp "$src/ui/ui.js" "$dst/ui.js"
    if [ -d "$src/scripts" ]; then
        mkdir -p "$dst/scripts"
        cp -r "$src/scripts"/* "$dst/scripts/"
    fi

    local bin
    bin="$(sed -n 's/.*"binary"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$src/plugin.json" | head -n 1)"
    if [ -n "$bin" ] && [ -d "$src/cmd/$bin" ]; then
        local rel_out="${dst#$ROOT_DIR/}/$bin"
        echo "==> Building plugin binary: $pid ($bin)"
        build_arm_bin "./plugins/$pid/cmd/$bin" "$rel_out"
    fi
}

echo "==> Running Go unit tests..."
run_go go test ./...

if [ "$TARGET" = "all" ] || [ "$TARGET" = "manager" ]; then
    BUNDLE="$DIST_DIR/bundle"
    rm -rf "$BUNDLE"
    mkdir -p "$BUNDLE/manager" "$BUNDLE/sdk/ui" "$BUNDLE/plugins"

    echo "==> Building valetudo-plugin-host (ARMv7)..."
    build_arm_bin "./manager/cmd/valetudo-plugin-host" "dist/bundle/manager/valetudo-plugin-host"

    cp "$ROOT_DIR/manager/config.json" "$BUNDLE/manager/config.json"
    cp "$ROOT_DIR/manager/ui/manager-ui.js" "$BUNDLE/manager/manager-ui.js"
    cp "$ROOT_DIR/manager/init/valetudo-plugins.init" "$BUNDLE/manager/valetudo-plugins.init"
    cp "$ROOT_DIR/manager/install.sh" "$BUNDLE/install.sh"
    cp "$ROOT_DIR/manager/uninstall.sh" "$BUNDLE/uninstall.sh"
    cp "$ROOT_DIR/sdk/ui/sdk.css" "$BUNDLE/sdk/ui/sdk.css"
    cp "$ROOT_DIR/sdk/ui/sdk.js" "$BUNDLE/sdk/ui/sdk.js"

    if [ "$TARGET" = "all" ]; then
        for pdir in "$ROOT_DIR/plugins"/*; do
            [ -d "$pdir" ] || continue
            pid="$(basename "$pdir")"
            case "$pid" in _*|.*) continue ;; esac
            build_plugin "$pid" "$BUNDLE/plugins/$pid"
        done
    fi
    echo "Done! Bundle ready at: $BUNDLE"
else
    POUT="$DIST_DIR/plugin-$TARGET"
    rm -rf "$POUT"
    build_plugin "$TARGET" "$POUT/$TARGET"
    cp "$ROOT_DIR/tools/install-plugin.sh" "$POUT/install-plugin.sh"
    echo "Done! Single-plugin bundle ready at: $POUT"
fi
