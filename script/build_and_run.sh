#!/usr/bin/env bash
set -euo pipefail

MODE="${1:-run}"
APP_NAME="GPUPulse"
BUNDLE_ID="com.flyoung.GPUPulse"
CONFIGURATION="${CONFIGURATION:-debug}"

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="$ROOT_DIR/dist"
APP_BUNDLE="$DIST_DIR/$APP_NAME.app"
APP_CONTENTS="$APP_BUNDLE/Contents"
APP_MACOS="$APP_CONTENTS/MacOS"
APP_BINARY="$APP_MACOS/$APP_NAME"
SOURCE_PLIST="$ROOT_DIR/Resources/Info.plist"

if [[ "$CONFIGURATION" != "debug" && "$CONFIGURATION" != "release" ]]; then
  echo "CONFIGURATION must be debug or release" >&2
  exit 2
fi

pkill -x "$APP_NAME" >/dev/null 2>&1 || true

cd "$ROOT_DIR"
swift build -c "$CONFIGURATION"
BUILD_BINARY="$(swift build -c "$CONFIGURATION" --show-bin-path)/$APP_NAME"

if [[ "$APP_BUNDLE" != "$ROOT_DIR/dist/GPUPulse.app" ]]; then
  echo "Refusing to stage an unexpected app path: $APP_BUNDLE" >&2
  exit 1
fi

rm -rf "$APP_BUNDLE"
mkdir -p "$APP_MACOS"
cp "$BUILD_BINARY" "$APP_BINARY"
cp "$SOURCE_PLIST" "$APP_CONTENTS/Info.plist"
chmod +x "$APP_BINARY"
/usr/bin/codesign --force --sign - "$APP_BUNDLE"

open_app() {
  /usr/bin/open -n "$APP_BUNDLE"
}

open_preview() {
  /usr/bin/open -n "$APP_BUNDLE" --args --ui-preview
}

case "$MODE" in
  run)
    open_app
    ;;
  --preview|preview)
    open_preview
    ;;
  --onboarding-preview|onboarding-preview)
    /usr/bin/open -n "$APP_BUNDLE" --args --ui-preview --clean-onboarding-preview
    ;;
  --debug|debug)
    lldb -- "$APP_BINARY"
    ;;
  --logs|logs)
    open_app
    /usr/bin/log stream --info --style compact --predicate "process == \"$APP_NAME\""
    ;;
  --telemetry|telemetry)
    open_app
    /usr/bin/log stream --info --style compact --predicate "subsystem == \"$BUNDLE_ID\""
    ;;
  --verify|verify)
    open_app
    sleep 2
    pgrep -x "$APP_NAME" >/dev/null
    ;;
  *)
    echo "usage: $0 [run|--preview|--onboarding-preview|--debug|--logs|--telemetry|--verify]" >&2
    exit 2
    ;;
esac
