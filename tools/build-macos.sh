#!/usr/bin/env bash
set -euo pipefail

if [[ "$(uname -s)" != Darwin ]]; then
  echo 'Build the macOS client on a Mac with the Xcode Command Line Tools.' >&2
  exit 1
fi

cd "$(dirname "$0")/.."
source tools/go-env.sh
sdk="$(xcrun --sdk macosx --show-sdk-path)"
arch="${GX_MAC_ARCH:-arm64}"
case "$arch" in
  arm64|amd64) ;;
  *) echo 'GX_MAC_ARCH must be arm64 or amd64.' >&2; exit 1 ;;
esac

output="$PWD/build/macos-$arch"
mkdir -p "$output"
app="$output/Shaiya GX.app"
stage="$(mktemp -d "$output/.gx-app-XXXXXXXX")"
trap 'rm -rf -- "$stage"' EXIT
mkdir -p "$stage/Contents/MacOS"
GX_MAC_ARCH="$arch" GX_BGFX_BUILD="$PWD/build/bgfx-macos-$arch" GX_BGFX_OUTPUT="$stage/Contents/MacOS" \
  MACOSX_DEPLOYMENT_TARGET=13.0 SDKROOT="$sdk" GOARCH="$arch" CC="$(xcrun --find clang)" \
  ./tools/build-bgfx-probe.sh --client
mkdir -p "$stage/Contents/Resources"
mv "$stage/Contents/MacOS/"{shaders,bgfx-licenses} "$stage/Contents/Resources/"
codesign --force --sign - "$stage/Contents/MacOS/libbgfx.dylib"
cat > "$stage/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleExecutable</key><string>Shaiya GX</string>
  <key>CFBundleIdentifier</key><string>org.shaiyagx.client</string>
  <key>CFBundleName</key><string>Shaiya GX</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>LSMinimumSystemVersion</key><string>13.0</string>
  <key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
PLIST
plutil -lint "$stage/Contents/Info.plist"
xcrun vtool -show-build "$stage/Contents/MacOS/Shaiya GX" |
  awk '$1 == "minos" && $2 == "13.0" { found=1 } END { exit !found }'
codesign --force --sign - "$stage"
if [[ -e "$app" ]]; then
  backup="$(mktemp -d "$output/.previous-XXXXXXXX")"
  mv "$app" "$backup/"
fi
mv "$stage" "$app"
printf '%s\n' "$app"
