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
    chmod 0755 "$stage/t3-wrapper${ext}" 2>/dev/null || true
    for agent in "${AGENTS[@]}"; do
      if [[ "$GOOS" == "windows" ]]; then
        ln "$stage/t3-wrapper.exe" "$stage/${agent}-t3-wrapper.exe" 2>/dev/null || cp "$stage/t3-wrapper.exe" "$stage/${agent}-t3-wrapper.exe"
      else
        ln -s "t3-wrapper" "$stage/${agent}-t3-wrapper"
      fi
    done
    if [[ "$GOOS" == "linux" ]]; then
      cat > "$stage/t3-wrapper.desktop" <<'EOF'
[Desktop Entry]
Version=1.0
Type=Application
Name=T3 Wrapper
Comment=Interactive setup and manager for T3 Code CLI wrappers
Exec=sh -c 'exec "$(dirname "$1")/t3-wrapper" --menu' _ %k
Icon=utilities-terminal
Terminal=true
Categories=Development;Utility;
StartupNotify=true
EOF
      chmod 0755 "$stage/t3-wrapper.desktop"
    fi
    if [[ "$GOOS" != "windows" ]]; then
      ln -s "t3-wrapper" "$stage/kilocode-t3-wrapper"
      tar -C "$stage" -czf "$DIST_DIR/t3-wrapper-bundle-${GOOS}-${GOARCH}.tar.gz" .
    else
      ln "$stage/t3-wrapper.exe" "$stage/kilocode-t3-wrapper.exe" 2>/dev/null || cp "$stage/t3-wrapper.exe" "$stage/kilocode-t3-wrapper.exe"
      (cd "$stage" && python3 -m zipfile -c "$DIST_DIR/t3-wrapper-bundle-${GOOS}-${GOARCH}.zip" .)
    fi
    rm -rf "$stage"

    if [[ "$GOOS" == "darwin" ]]; then
      plist_ver="${VERSION#v}"
      app_stage="$DIST_DIR/app-stage-${GOOS}-${GOARCH}"
      app_root="$app_stage/T3 Wrapper.app"
      mkdir -p "$app_root/Contents/MacOS" "$app_root/Contents/Resources"
      printf 'APPL????' > "$app_root/Contents/PkgInfo"
      cat > "$app_root/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>en</string>
  <key>CFBundleExecutable</key>
  <string>t3-wrapper</string>
  <key>CFBundleIdentifier</key>
  <string>com.kholifanalfon.t3wrapper</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>T3 Wrapper</string>
  <key>CFBundleDisplayName</key>
  <string>T3 Wrapper</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>${plist_ver}</string>
  <key>CFBundleVersion</key>
  <string>${plist_ver}</string>
  <key>LSMinimumSystemVersion</key>
  <string>11.0</string>
  <key>LSUIElement</key>
  <true/>
  <key>NSHighResolutionCapable</key>
  <true/>
</dict>
</plist>
EOF
      cp "$out_path" "$app_root/Contents/MacOS/t3-wrapper"
      chmod 0755 "$app_root/Contents/MacOS/t3-wrapper"
      app_zip="$DIST_DIR/t3-wrapper-app-${GOOS}-${GOARCH}.zip"
      if command -v zip >/dev/null 2>&1; then
        (cd "$app_stage" && zip -ryq "$app_zip" "T3 Wrapper.app")
      else
        python3 - "$app_stage" "$app_zip" <<'PY'
import os, stat, sys, zipfile
root_dir, out_zip = sys.argv[1], sys.argv[2]
with zipfile.ZipFile(out_zip, "w", compression=zipfile.ZIP_DEFLATED) as zf:
    for cur, dirs, files in os.walk(root_dir):
        rel_dir = os.path.relpath(cur, root_dir)
        if rel_dir != ".":
            st = os.stat(cur)
            zi = zipfile.ZipInfo(rel_dir.replace(os.sep, "/") + "/")
            zi.create_system = 3
            zi.external_attr = (stat.S_IFDIR | (st.st_mode & 0o777)) << 16
            zf.writestr(zi, b"")
        for fn in sorted(files):
            full = os.path.join(cur, fn)
            rel = os.path.relpath(full, root_dir).replace(os.sep, "/")
            st = os.stat(full)
            zi = zipfile.ZipInfo(rel)
            zi.create_system = 3
            zi.external_attr = (stat.S_IFREG | (st.st_mode & 0o777)) << 16
            with open(full, "rb") as f:
                zf.writestr(zi, f.read())
PY
      fi
      rm -rf "$app_stage"
    fi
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
