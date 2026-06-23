#!/bin/bash
set -euo pipefail

# ──────────────────────────────────────────────────────────────────────────────
# go-wails-starter build script
# Usage: ./scripts/build.sh [--version X.Y.Z] [--dev] [--package]
#
#   --version X.Y.Z   Override version (accepts v1.2.3 / 1.2.3 / 1.2.3.4)
#   --dev             Build in development mode (uses Vite dev server)
#   --package         Package the build into a distributable (NSIS/DMG/AppImage)
#   --server          Build in server mode (no GUI, HTTP server only)
#   --docker          Build Docker image for server mode
#   --help            Show this help
# ──────────────────────────────────────────────────────────────────────────────

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BIN_DIR="$ROOT_DIR/bin"
CONFIG_YML="$ROOT_DIR/build/config.yml"

# ── Parse flags ──────────────────────────────────────────────────────────────
VERSION=""
BUILD_ARGS=()
PACKAGE=false

while [[ $# -gt 0 ]]; do
	case "$1" in
		--version)
			VERSION="$2"
			shift 2
			;;
		--dev)
			BUILD_ARGS+=("DEV=true")
			shift
			;;
		--package)
			PACKAGE=true
			shift
			;;
		--server)
			BUILD_ARGS+=("TAGS=server")
			shift
			;;
		--docker)
			echo "→ Building Docker image..."
			cd "$ROOT_DIR"
			task build:docker
			exit 0
			;;
		--help)
			# Print comment header (lines 3 until first code line)
			sed -n '/^ROOT_DIR/q; 3,$p' "$0" | sed -n '/^#/{s/^# \?//; p}'
			exit 0
			;;
		*)
			echo "Unknown flag: $1"
			exit 1
			;;
	esac
done

# ── Ensure dependencies ──────────────────────────────────────────────────────
if ! command -v wails3 &>/dev/null; then
	echo "❌ wails3 not found. Install it first: go install github.com/wailsapp/wails/v3/cmd/wails3@latest"
	exit 1
fi

# ── Override version if provided ─────────────────────────────────────────────
if [ -n "$VERSION" ]; then
	# Normalise version: strip leading "v", pad to 4 segments for Windows
	NORM_VERSION="$VERSION"
	NORM_VERSION="${NORM_VERSION#v}"                # v1.0.1 → 1.0.1

	# Count segments and pad to 4 (X.Y.Z.W)
	SEGMENTS=$(echo "$NORM_VERSION" | tr -cd '.' | wc -c)
	case "$SEGMENTS" in
		0) NORM_VERSION="$NORM_VERSION.0.0.0" ;;     # 1 → 1.0.0.0
		1) NORM_VERSION="$NORM_VERSION.0.0" ;;       # 1.0 → 1.0.0.0
		2) NORM_VERSION="$NORM_VERSION.0" ;;         # 1.0.1 → 1.0.1.0
	esac

	echo "→ Version: $VERSION → $NORM_VERSION"

	if command -v yq &>/dev/null; then
		yq eval -i ".info.version = \"$NORM_VERSION\"" "$CONFIG_YML"
	else
		sed -i "s/^  version: \".*\"/  version: \"$NORM_VERSION\"/" "$CONFIG_YML"
	fi
	echo "→ Version set to $NORM_VERSION in build/config.yml"

	# Regenerate platform assets (Info.plist, AndroidManifest, etc.)
	echo "→ Updating build assets from config.yml..."
	cd "$ROOT_DIR"
	task common:update:build-assets 2>&1 || echo "⚠️  update:build-assets failed — you may need to run it manually"

	# Directly sync build/windows/info.json (used by .syso generation)
	INFO_JSON="$ROOT_DIR/build/windows/info.json"
	if [ -f "$INFO_JSON" ] && command -v jq &>/dev/null; then
		jq --arg v "$NORM_VERSION" \
			'.fixed.file_version = $v | .info["0000"].ProductVersion = $v' \
			"$INFO_JSON" > "${INFO_JSON}.tmp" && mv "${INFO_JSON}.tmp" "$INFO_JSON"
		echo "→ Synced version $NORM_VERSION to windows/info.json"
	elif [ -f "$INFO_JSON" ]; then
		# Fallback: sed-based replacement
		sed -i "s/\"file_version\": \".*\"/\"file_version\": \"$NORM_VERSION\"/" "$INFO_JSON"
		sed -i "s/\"ProductVersion\": \".*\"/\"ProductVersion\": \"$NORM_VERSION\"/" "$INFO_JSON"
		echo "→ Synced version $NORM_VERSION to windows/info.json (via sed)"
	fi
fi

# ── Pre-build: install frontend deps ─────────────────────────────────────────
if [ -f "$ROOT_DIR/frontend/package.json" ]; then
	echo "→ Installing frontend dependencies..."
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


# ── Build ─────────────────────────────────────────────────────────────────────
echo "→ Building application..."
if [ "${#BUILD_ARGS[@]}" -gt 0 ]; then
	# shellcheck disable=SC2068
	wails3 build ${BUILD_ARGS[@]}
else
	wails3 build
fi

# ── Copy configs to bin ──────────────────────────────────────────────────────
echo "→ Copying configs to $BIN_DIR/configs/"
mkdir -p "$BIN_DIR/configs"
cp "$ROOT_DIR/configs/config.yaml" "$BIN_DIR/configs/config.yaml"

# ── Package ──────────────────────────────────────────────────────────────────
if [ "$PACKAGE" = true ]; then
	echo "→ Packaging application..."
	cd "$ROOT_DIR"
	task package
fi

# ── Done ─────────────────────────────────────────────────────────────────────
echo ""
echo "✅ Build complete!"
echo "   Config:  $BIN_DIR/configs/config.yaml"
echo "   Logs:    $BIN_DIR/logs/"
echo ""
echo "   Run: $BIN_DIR/go-wails-starter.exe"
