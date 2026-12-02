#!/usr/bin/env bash
# Build the Linux client, optionally with the GX Server and unit checks.
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/go-env.sh

if (( $# > 1 )) || [[ -n ${1:-} && $1 != --client ]]; then
  echo 'Usage: tools/build.sh [--client]' >&2
  exit 2
fi

output=${GX_CLIENT_OUTPUT:-$PWD/build/client}
mkdir -p "$output"
staged=$(mktemp -d "$output/.gx-client.XXXXXX")
trap 'rm -rf -- "$staged"' EXIT
go build -tags vulkan -o "$staged/Shaiya GX" ./cmd/shaiya
mv -f -- "$staged/Shaiya GX" "$output/Shaiya GX"
if [[ ${1:-} == --client ]]; then
  exit 0
fi
mkdir -p build server/build
go vet -tags vulkan ./...
for c in shaiyacli assets; do
  go build -o "build/$c" "./cmd/$c"
done
./server/tools/build.sh
go test -tags vulkan -vet=off ./...
