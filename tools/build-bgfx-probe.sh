#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/go-env.sh

target=./cmd/gxrenderprobe
name=gxrenderprobe
if [[ ${1:-} == --client ]]; then
  target=./cmd/shaiya
  name="Shaiya GX"
  shift
fi
if (( $# )); then
  echo "Usage: $0 [--client]" >&2
  exit 2
fi

host="$(uname -s)"
platform_options=()
link_options=""
executable_suffix=""
shaderc_name=shaderc
use_rpath=true
case "$host" in
  Linux)
    library_name=libbgfx.so
    backends=(2 4)
    link_options="-Wl,--as-needed"
    ;;
  Darwin)
    library_name=libbgfx.dylib
    backends=(5)
    if [[ -n "${GX_MAC_ARCH:-}" ]]; then
      mac_arch="$GX_MAC_ARCH"
      [[ "$mac_arch" != amd64 ]] || mac_arch=x86_64
      platform_options+=("-DCMAKE_OSX_ARCHITECTURES=$mac_arch" -DCMAKE_OSX_DEPLOYMENT_TARGET=13.0)
    fi
    platform_options=(-DCMAKE_BUILD_WITH_INSTALL_NAME_DIR=ON -DCMAKE_INSTALL_NAME_DIR=@rpath)
    ;;
  MINGW64*|UCRT64*)
    library_name='*bgfx.dll'
    executable_suffix=.exe
    shaderc_name=shaderc.exe
    backends=(1 2 3 4)
    use_rpath=false
    ;;
  *)
    echo 'Run GX bgfx builds from Linux, macOS or an MSYS2 MinGW-w64 shell.' >&2
    exit 1
    ;;
esac
root="${GX_BGFX_BUILD:-$PWD/build/bgfx}"
mkdir -p "$root"
root="$(cd "$root" && pwd -P)"
output="${GX_BGFX_OUTPUT:-$root}"
mkdir -p "$output"
output="$(cd "$output" && pwd -P)"
staging="$(mktemp -d "$output/.gx-build.XXXXXXXX")"
trap 'rm -rf -- "$staging"' EXIT
source_dir="$root/bgfx.cmake"
revision=c07b70ddc18d84538a460d6b022b6bb22d0e0950
if [[ ! -d "$source_dir/.git" ]]; then
  git init -q "$source_dir"
  git -C "$source_dir" fetch --depth=1 https://github.com/bkaradzic/bgfx.cmake.git "$revision"
  git -C "$source_dir" checkout --detach FETCH_HEAD
fi
if [[ "$(git -C "$source_dir" rev-parse HEAD)" != "$revision" ]]; then
  echo "Expected bgfx.cmake revision $revision in $source_dir" >&2
  exit 1
fi
cmake -S "$source_dir" -B "$root/build" -G Ninja -DCMAKE_BUILD_TYPE=Release \
  -DBGFX_BUILD_EXAMPLES=OFF -DBGFX_BUILD_TOOLS=ON -DBGFX_BUILD_TESTS=OFF -DBGFX_LIBRARY_TYPE=SHARED "${platform_options[@]}"
cmake --build "$root/build" --target bgfx shaderc --parallel "${GX_BGFX_JOBS:-6}"
include="$root/build/_deps/bgfx-src/include"
library="$(find "$root/build" -name "$library_name" -print)"
library="${library%%$'\n'*}"
if [[ -z "$library" ]]; then
  echo 'The bgfx shared library was not produced.' >&2
  exit 1
fi
shaderc="$(find "$root/build" -type f -name "$shaderc_name" -print)"
shaderc="${shaderc%%$'\n'*}"
if [[ ! -x "$shaderc" ]]; then
  echo 'The bgfx shader compiler was not produced.' >&2
  exit 1
fi
tools/build-bgfx-shaders.sh "$shaderc" "$root/build/_deps/bgfx-src/src" "$staging/shaders" "${backends[@]}"
mkdir -p "$staging/bgfx-licenses"
for dependency in bgfx bx bimg; do
  cp "$root/build/_deps/$dependency-src/LICENSE" "$staging/bgfx-licenses/$dependency.txt"
done
library_dir="$(dirname "$library")"
rpath="$library_dir"
if [[ "$host" == Linux ]]; then
  cp -L "$library" "$staging/$library_name"
  rpath='$ORIGIN'
elif [[ "$host" == Darwin ]]; then
  cp -L "$library" "$staging/$library_name"
  rpath=@loader_path
fi
bx_include="$root/build/_deps/bx-src/include"
if [[ "$executable_suffix" == .exe ]]; then
  cp -L "$library" "$staging/"
  # Native Go passes CGO flags to MinGW without MSYS path translation.
  include="$(cygpath -m "$include")"
  bx_include="$(cygpath -m "$bx_include")"
  library_dir="$(cygpath -m "$library_dir")"
  for runtime in libgcc_s_seh-1.dll libstdc++-6.dll libwinpthread-1.dll; do
    runtime_path="$("${CXX:-g++}" -print-file-name="$runtime")"
    if [[ -f "$runtime_path" ]]; then
      cp -L "$runtime_path" "$staging/"
    fi
  done
fi
export CGO_CFLAGS="${CGO_CFLAGS:-} \"-I$include\" \"-I$bx_include\""
export CGO_LDFLAGS="$link_options ${CGO_LDFLAGS:-} \"-L$library_dir\" -lbgfx"
if "$use_rpath"; then
  export CGO_LDFLAGS="$CGO_LDFLAGS \"-Wl,-rpath,$rpath\""
fi
probe="$output/$name$executable_suffix"
CGO_ENABLED=1 go build -tags gx_bgfx -o "$staging/$name$executable_suffix" "$target"

# Publish only completed files. In-place copies can corrupt the mappings of
# the client already running from this directory.
for backend in "${backends[@]}"; do
  mkdir -p "$output/shaders/$backend"
  mv -f -- "$staging/shaders/$backend/"*.bin "$output/shaders/$backend/"
done
mkdir -p "$output/bgfx-licenses"
mv -f -- "$staging/bgfx-licenses/"*.txt "$output/bgfx-licenses/"
for library_file in "$staging/"*.so "$staging/"*.dylib "$staging/"*.dll; do
  if [[ -f "$library_file" ]]; then
    mv -f -- "$library_file" "$output/"
  fi
done
mv -f -- "$staging/$name$executable_suffix" "$probe"
printf '%s\n' "$probe"
