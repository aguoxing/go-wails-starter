#!/bin/bash
set -euo pipefail

# ──────────────────────────────────────────────────────────────────────────────
# go-wails-starter build script
# Usage: ./scripts/build.sh [flags]
#
#   --version X.Y.Z    Set version (accepts v1.2.3 / 1.2.3)
#   --dev              Development build (Vite dev server)
#   --package          Create distributable (NSIS/DMG/AppImage)
#   --server           Server mode (no GUI, HTTP server only)
#   --docker           Build Docker image for server mode
#   --release          Build release packages: zip + SHA256SUMS [+ sign]
#   --platform LIST    Comma-separated: windows/amd64,darwin/arm64,linux/amd64
#                      or "all" for all 5 common platforms.
#                      Default: current platform only.
#   --sign-key PATH    Ed25519 private key for signing (requires --release)
#   --help             Show this help
# ──────────────────────────────────────────────────────────────────────────────

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BIN_DIR="$ROOT_DIR/bin"
CONFIG_YML="$ROOT_DIR/build/config.yml"
RELEASE_DIR="$ROOT_DIR/release"
APP_NAME="go-wails-starter"

ALL_PLATFORMS=(
    "windows/amd64"
    "darwin/amd64"
    "darwin/arm64"
    "linux/amd64"
    "linux/arm64"
)

# ── Parse flags ──────────────────────────────────────────────────────────────
VERSION=""
BUILD_ARGS=()
PACKAGE=false
RELEASE=false
SIGN_KEY=""
PLATFORMS=()

while [[ $# -gt 0 ]]; do
    case "$1" in
        --version)  VERSION="$2"; shift 2 ;;
        --dev)      BUILD_ARGS+=("DEV=true"); shift ;;
        --package)  PACKAGE=true; shift ;;
        --server)   BUILD_ARGS+=("TAGS=server"); shift ;;
        --docker)   cd "$ROOT_DIR"; task build:docker; exit 0 ;;
        --release)  RELEASE=true; shift ;;
        --sign-key) SIGN_KEY="$2"; shift 2 ;;
        --platform)
            IFS=',' read -ra parts <<< "$2"
            for p in "${parts[@]}"; do
                if [ "$p" = "all" ]; then
                    PLATFORMS=("${ALL_PLATFORMS[@]}")
                    break
                fi
                PLATFORMS+=("$p")
            done
            shift 2 ;;
        --help)
            sed -n '/^ROOT_DIR/q; 3,$p' "$0" | sed -n '/^#/{s/^# \?//; p}'
            exit 0 ;;
        *) echo "Unknown flag: $1"; exit 1 ;;
    esac
done

# Default to current platform if none specified.
if [ ${#PLATFORMS[@]} -eq 0 ]; then
    case "$(uname -s)" in
        MINGW*|MSYS*|CYGWIN*) CUR_OS="windows" ;;
        Darwin)                CUR_OS="darwin" ;;
        Linux)                 CUR_OS="linux" ;;
        *) echo "Unknown OS: $(uname -s)"; exit 1 ;;
    esac
    case "$(uname -m)" in
        x86_64|amd64)  CUR_ARCH="amd64" ;;
        arm64|aarch64) CUR_ARCH="arm64" ;;
        *) echo "Unknown arch: $(uname -m)"; exit 1 ;;
    esac
    PLATFORMS=("$CUR_OS/$CUR_ARCH")
fi

# ── Dependencies ──────────────────────────────────────────────────────────────
require() { command -v "$1" &>/dev/null || { echo "❌ $1 not found"; exit 1; }; }
require wails3

# Cross-platform zip and sha256 helpers.
do_zip() {
    local src="$1" dst="$2"
    if command -v zip &>/dev/null; then
        (cd "$(dirname "$src")" && zip -r "$dst" "$(basename "$src")")
    elif command -v powershell &>/dev/null; then
        local wsrc wdst
        wsrc=$(echo "$src" | sed 's|^/\([a-z]\)/|\1:/|' | sed 's|/|\\|g')
        wdst=$(echo "$dst" | sed 's|^/\([a-z]\)/|\1:/|' | sed 's|/|\\|g')
        powershell -Command "Compress-Archive -Path '$wsrc' -DestinationPath '$wdst' -Force"
    else
        echo "❌ zip or powershell required"; exit 1
    fi
}

do_sha256() {
    local file="$1"
    if command -v sha256sum &>/dev/null; then
        sha256sum "$file"
    elif command -v shasum &>/dev/null; then
        shasum -a 256 "$file" | sed 's| .*/|  |'
    elif command -v certutil &>/dev/null; then
        # certutil -hashfile outputs lines; grab the hash
        local hash
        hash=$(certutil -hashfile "$file" SHA256 | sed -n '2p' | tr -d ' ')
        echo "$hash  $(basename "$file")"
    else
        echo "❌ sha256sum / shasum / certutil required"; exit 1
    fi
}

# ── Version bumps ─────────────────────────────────────────────────────────────
VERSION="${VERSION:-0.0.0}"
SEMVER="${VERSION#v}"

if [ -n "${VERSION:-}" ] && [ "$VERSION" != "0.0.0" ]; then
    NORM_VERSION="$SEMVER"
    SEGMENTS=$(echo "$NORM_VERSION" | tr -cd '.' | wc -c)
    case "$SEGMENTS" in
        0) NORM_VERSION="$NORM_VERSION.0.0.0" ;;
        1) NORM_VERSION="$NORM_VERSION.0.0" ;;
        2) NORM_VERSION="$NORM_VERSION.0" ;;
    esac

    if command -v yq &>/dev/null; then
        yq eval -i ".info.version = \"$NORM_VERSION\"" "$CONFIG_YML"
    else
        sed -i "s/^  version: \".*\"/  version: \"$NORM_VERSION\"/" "$CONFIG_YML"
    fi
    cd "$ROOT_DIR"
    task common:update:build-assets 2>&1 || true

    INFO_JSON="$ROOT_DIR/build/windows/info.json"
    if [ -f "$INFO_JSON" ] && command -v jq &>/dev/null; then
        jq --arg v "$NORM_VERSION" \
            '.fixed.file_version = $v | .info["0000"].ProductVersion = $v' \
            "$INFO_JSON" > "${INFO_JSON}.tmp" && mv "${INFO_JSON}.tmp" "$INFO_JSON"
    elif [ -f "$INFO_JSON" ]; then
        sed -i "s/\"file_version\": \".*\"/\"file_version\": \"$NORM_VERSION\"/" "$INFO_JSON"
        sed -i "s/\"ProductVersion\": \".*\"/\"ProductVersion\": \"$NORM_VERSION\"/" "$INFO_JSON"
    fi
fi

# ── Frontend deps ─────────────────────────────────────────────────────────────
if [ -f "$ROOT_DIR/frontend/package.json" ]; then
    cd "$ROOT_DIR/frontend"
    if [ -f "pnpm-lock.yaml" ]; then
        pnpm install --frozen-lockfile 2>/dev/null || pnpm install
    elif [ -f "package-lock.json" ]; then
        npm ci 2>/dev/null || npm install
    elif [ -f "yarn.lock" ]; then
        yarn install --frozen-lockfile 2>/dev/null || yarn install
    else
        npm install
    fi
    cd "$ROOT_DIR"
fi

# ── Build each platform ───────────────────────────────────────────────────────
if [ "$RELEASE" = true ]; then
    rm -rf "$RELEASE_DIR"
    mkdir -p "$RELEASE_DIR"
fi

for PLAT in "${PLATFORMS[@]}"; do
    OS="${PLAT%/*}"
    ARCH="${PLAT#*/}"
    EXE_EXT=""
    [ "$OS" = "windows" ] && EXE_EXT=".exe"

    RELEASE_NAME="${APP_NAME}-v${SEMVER}-${OS}-${ARCH}"
    BIN_NAME="${APP_NAME}${EXE_EXT}"

    echo ""
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo "→ Building $RELEASE_NAME ..."
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

    cd "$ROOT_DIR"
    if [ "${#BUILD_ARGS[@]}" -gt 0 ]; then
        GOOS="$OS" GOARCH="$ARCH" wails3 build ${BUILD_ARGS[@]}
    else
        GOOS="$OS" GOARCH="$ARCH" wails3 build
    fi

    # Copy configs alongside the binary.
    mkdir -p "$BIN_DIR/configs"
    cp "$ROOT_DIR/configs/config.yaml" "$BIN_DIR/configs/config.yaml"

    # ── Release packaging ─────────────────────────────────────────────────────
    if [ "$RELEASE" = true ]; then
        STAGING="$RELEASE_DIR/$RELEASE_NAME"
        mkdir -p "$STAGING"

        cp "$BIN_DIR/$BIN_NAME" "$STAGING/"
        cp -r "$BIN_DIR/configs" "$STAGING/configs"

        # Copy shared libs if present.
        for ext in dll so dylib; do
            cp "$BIN_DIR"/*.$ext "$STAGING/" 2>/dev/null || true
        done

        cd "$ROOT_DIR"
        ZIP_FILE="$RELEASE_DIR/${RELEASE_NAME}.zip"
        rm -f "$ZIP_FILE"
        do_zip "$RELEASE_DIR/$RELEASE_NAME" "$ZIP_FILE"

        # Append to combined SHA256SUMS.
        (cd "$RELEASE_DIR" && do_sha256 "$(basename "$ZIP_FILE")") >> "$RELEASE_DIR/SHA256SUMS"

        # Sign if key provided.
        if [ -n "$SIGN_KEY" ]; then
            SIGN_BIN="$RELEASE_DIR/${RELEASE_NAME}.sig"
            if command -v openssl &>/dev/null; then
                openssl pkeyutl -sign -inkey "$SIGN_KEY" -in "$RELEASE_DIR/$ZIP_FILE" \
                    -out "$SIGN_BIN" -rawin 2>/dev/null || true
            fi
        fi

        rm -rf "$STAGING"
        echo "   → $ZIP_FILE"
    fi
done

# ── Package ───────────────────────────────────────────────────────────────────
if [ "$PACKAGE" = true ]; then
    cd "$ROOT_DIR"
    task package
fi

# ── Done ─────────────────────────────────────────────────────────────────────
echo ""
if [ "$RELEASE" = true ]; then
    echo "✅ Release built ($OS/$ARCH):"
    ls -lh "$RELEASE_DIR"/*.zip "$RELEASE_DIR"/SHA256SUMS 2>/dev/null
    [ -n "$SIGN_KEY" ] && ls -lh "$RELEASE_DIR"/*.sig 2>/dev/null
    echo ""
    echo "Upload to GitHub release:"
    echo "  Assets: $(ls "$RELEASE_DIR"/*.zip | tr '\n' ' ')"
    echo "  Sidecar: $RELEASE_DIR/SHA256SUMS"
else
    echo "✅ Build complete!"
    echo "   Binary:  $BIN_DIR/$BIN_NAME"
    echo "   Config:  $BIN_DIR/configs/config.yaml"
    echo ""
    echo "   Run: $BIN_DIR/$BIN_NAME"
fi
