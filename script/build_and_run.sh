#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mode="${1:-run}"
app="$PWD/dist/GPUPulse.app"
bin="$app/Contents/MacOS/GPUPulse"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
args=(-trimpath)
case "${CONFIGURATION:-debug}" in
  debug) ;;
  release) args+=(-ldflags "-s -w") ;;
  *) echo "CONFIGURATION must be debug or release" >&2; exit 2 ;;
esac
export CGO_ENABLED=0
export MACOSX_DEPLOYMENT_TARGET=14.0
go build "${args[@]}" -o "$bin" .
cp Resources/GPUPulse.icns "$app/Contents/Resources/"
cp Resources/Info.plist "$app/Contents/Info.plist"
/usr/bin/codesign --force --sign - "$app"
/usr/bin/codesign --verify --strict "$app"
case "$mode" in
  --build|build) ;;
  run) /usr/bin/open "$app" ;;
  --preview|preview) /usr/bin/open -n "$app" --args --ui-preview ;;
  --onboarding-preview|onboarding-preview) /usr/bin/open -n "$app" --args --ui-preview --clean-onboarding-preview ;;
  --debug|debug) exec lldb -- "$bin" ;;
  --logs|logs|--telemetry|telemetry) exec "$bin" ;;
  --verify|verify)
    "$bin" --clean-onboarding-preview &
    pid=$!
    trap 'kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true' EXIT
    sleep 2
    kill -0 "$pid"
    ;;
  *) echo "usage: $0 [--build|--preview|--onboarding-preview|--verify|--debug|--logs]" >&2; exit 2 ;;
esac
