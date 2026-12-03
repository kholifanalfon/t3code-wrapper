#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="${DIST_DIR:-$ROOT_DIR/dist}"
VERSION="${VERSION:-$(git -C "$ROOT_DIR" describe --tags --always --dirty 2>/dev/null || echo "1.0.0")}"
GO_BIN="${GO_BIN:-$(command -v go || echo "$HOME/.local/go/bin/go")}"
BUNDLE_ALL=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --bundle-all)
      BUNDLE_ALL=1
      shift
      ;;
    --version)
      VERSION="$2"
      shift 2
      ;;
    --dist)
      DIST_DIR="$2"
      shift 2
      ;;
    *)
      echo "Unknown option: $1" >&2
      exit 2
      ;;
  esac
done

if [[ ! -x "$GO_BIN" ]]; then
  echo "Error: go binary not found at $GO_BIN" >&2
  exit 1
fi

AGENTS=(
  aider claude cline codex crush deerflow dsh gemini goose
  hermes kilo muse opencode openhands pi qwen zcode
)

TARGETS=(
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
  "windows/amd64"
  "windows/arm64"
)

rm -rf "$DIST_DIR"
mkdir -p "$DIST_DIR"

echo "Building t3-wrapper $VERSION using $GO_BIN ..."
for target in "${TARGETS[@]}"; do
  GOOS="${target%/*}"
  GOARCH="${target#*/}"
  ext=""
  if [[ "$GOOS" == "windows" ]]; then
    ext=".exe"
  fi
  out_name="t3-wrapper-${GOOS}-${GOARCH}${ext}"
  out_path="$DIST_DIR/$out_name"

  echo "  -> $out_name"
  CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
    "$GO_BIN" build -trimpath -ldflags "-s -w -X main.Version=${VERSION}" \
    -o "$out_path" "$ROOT_DIR/cmd/t3-wrapper"

  if [[ "$BUNDLE_ALL" -eq 1 ]]; then
    stage="$DIST_DIR/stage-${GOOS}-${GOARCH}"
    mkdir -p "$stage"
    cp "$out_path" "$stage/t3-wrapper${ext}"
    for agent in "${AGENTS[@]}"; do
      if [[ "$GOOS" == "windows" ]]; then
        ln "$stage/t3-wrapper.exe" "$stage/${agent}-t3-wrapper.exe" 2>/dev/null || cp "$stage/t3-wrapper.exe" "$stage/${agent}-t3-wrapper.exe"
      else
        ln -s "t3-wrapper" "$stage/${agent}-t3-wrapper"
      fi
    done
    if [[ "$GOOS" != "windows" ]]; then
      ln -s "t3-wrapper" "$stage/kilocode-t3-wrapper"
      tar -C "$stage" -czf "$DIST_DIR/t3-wrapper-bundle-${GOOS}-${GOARCH}.tar.gz" .
    else
      ln "$stage/t3-wrapper.exe" "$stage/kilocode-t3-wrapper.exe" 2>/dev/null || cp "$stage/t3-wrapper.exe" "$stage/kilocode-t3-wrapper.exe"
      (cd "$stage" && python3 -m zipfile -c "$DIST_DIR/t3-wrapper-bundle-${GOOS}-${GOARCH}.zip" .)
    fi
    rm -rf "$stage"
  fi
done

(
  cd "$DIST_DIR"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum t3-wrapper-* > checksums.txt
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 t3-wrapper-* > checksums.txt
  fi
)

echo "Done! Release artifacts in $DIST_DIR:"
ls -lh "$DIST_DIR"
