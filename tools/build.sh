#!/usr/bin/env bash
# Build the Linux client, optionally with the GX Server and unit checks.
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/go-env.sh

if (( $# > 1 )); then
  echo 'Usage: tools/build.sh [--client | --opengl]' >&2
  exit 2
fi

case "${1:-}" in
  --client)
    GX_BGFX_OUTPUT="${GX_BGFX_OUTPUT:-$PWD/build/client}" exec tools/build-bgfx-probe.sh --client
    ;;
  --opengl|'')
    ;;
  *)
    echo 'Usage: tools/build.sh [--client | --opengl]' >&2
    exit 2
    ;;
esac

mkdir -p build server/build
go vet ./...
if [[ ${1:-} == --opengl ]]; then
  go build -o 'build/Shaiya GX' ./cmd/shaiya
else
  GX_BGFX_OUTPUT="${GX_BGFX_OUTPUT:-$PWD/build/client}" tools/build-bgfx-probe.sh --client
fi
for c in shaiyacli assets; do
  go build -o "build/$c" "./cmd/$c"
done
./server/tools/build.sh
go test -vet=off ./...
