#!/bin/sh
# LoveForge installer for Linux (amd64/arm64).
#
#   curl -fsSL https://raw.githubusercontent.com/wayback09/LoveForge/main/install.sh | sh
#
# Downloads the latest release binary into ~/.local/bin (override with
# LOVEFORGE_INSTALL_DIR) and makes it executable. Requires: curl, and at
# runtime GTK 3 libraries (libgtk-3-0 on Debian/Ubuntu) plus LÖVE 11.5
# for playtests/exports (https://love2d.org).
set -eu

REPO="${LOVEFORGE_REPO:-wayback09/LoveForge}"
INSTALL_DIR="${LOVEFORGE_INSTALL_DIR:-$HOME/.local/bin}"

case "$(uname -s)" in
  Linux) ;;
  *)
    echo "error: this installer is for Linux. On Windows/macOS, download the" >&2
    echo "binary for your system from: https://github.com/$REPO/releases/latest" >&2
    exit 1
    ;;
esac

case "$(uname -m)" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *)
    echo "error: unsupported architecture: $(uname -m)" >&2
    exit 1
    ;;
esac

ASSET="loveforge-linux-$ARCH"
URL="https://github.com/$REPO/releases/latest/download/$ASSET"

if ! command -v curl >/dev/null 2>&1; then
  echo "error: curl is required to download LoveForge." >&2
  echo "Install curl with your package manager, or download $ASSET from:" >&2
  echo "  https://github.com/$REPO/releases/latest" >&2
  exit 1
fi

mkdir -p "$INSTALL_DIR"
TMP="$(mktemp)"
trap 'rm -f "$TMP"' EXIT INT TERM

echo "Downloading $ASSET ..."
if ! curl -fL --progress-bar -o "$TMP" "$URL"; then
  echo "error: download failed. Check your connection, or get the file from:" >&2
  echo "  https://github.com/$REPO/releases/latest" >&2
  exit 1
fi

# Verify checksum when the release ships one.
SUMS_URL="https://github.com/$REPO/releases/latest/download/SHA256SUMS.txt"
if curl -fsSL -o "$TMP.sums" "$SUMS_URL" 2>/dev/null; then
  if grep -q " $ASSET\$" "$TMP.sums"; then
    if command -v sha256sum >/dev/null 2>&1; then
      (cd "$(dirname "$TMP")" && sha256sum -c --ignore-missing "$TMP.sums" >/dev/null 2>&1) || true
      EXPECTED="$(awk -v a="$ASSET" '$2 == a {print $1}' "$TMP.sums" | head -n1)"
      ACTUAL="$(sha256sum "$TMP" | awk '{print $1}')"
      if [ -n "$EXPECTED" ] && [ "$EXPECTED" != "$ACTUAL" ]; then
        echo "error: checksum mismatch for $ASSET (download may be corrupt)." >&2
        exit 1
      fi
      echo "Checksum OK."
    fi
  fi
  rm -f "$TMP.sums"
fi

chmod +x "$TMP"
mv "$TMP" "$INSTALL_DIR/loveforge"
trap - EXIT INT TERM

echo "Installed: $INSTALL_DIR/loveforge"
case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *)
    echo "Note: $INSTALL_DIR is not on your PATH. Add this to your shell profile:"
    echo "  export PATH=\"$INSTALL_DIR:\$PATH\""
    ;;
esac

if ! command -v love >/dev/null 2>&1; then
  echo "Note: LÖVE 11.5 was not found on PATH. Install it to playtest and export"
  echo "games: https://love2d.org (or set LOVE=/path/to/love)."
fi

echo ""
echo "Run:  loveforge doctor   # checks your setup"
echo "      loveforge new my-game -template topdown-rpg"
echo "      cd my-game && loveforge ."
