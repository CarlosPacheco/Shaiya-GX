#!/usr/bin/env bash
set -euo pipefail
if (( $# < 4 )); then
  echo 'Usage: build-bgfx-shaders.sh SHADERC BGFX_SRC OUTPUT BACKEND [BACKEND...]' >&2
  exit 2
fi
shaderc="$1"
bgfx_src="$2"
output="$3"
shift 3
sources="$(cd "$(dirname "$0")/../internal/bgfxgpu/shaders" && pwd)"
for backend in "$@"; do
  case "$backend" in
    1) platform=windows; profile=s_5_0 ;;
    2) platform=linux; profile=430 ;;
    3) platform=windows; profile=s_6_0 ;;
    4) platform=linux; profile=spirv ;;
    5) platform=osx; profile=metal ;;
    *) echo "Unknown shader backend $backend" >&2; exit 2 ;;
  esac
  mkdir -p "$output/$backend"
  for program in sprite mesh skin terrain terrain_layers pick particles water placed glow temporal shadow debug_lines; do
    varying=varying.def.sc
    if [[ "$program" != sprite ]]; then
      varying="varying_$program.def.sc"
      if [[ "$program" == terrain_layers ]]; then varying=varying_terrain.def.sc; fi
    fi
    for stage in v f; do
      source="${stage}s_$program.sc"
      if [[ ( "$program" == glow || "$program" == temporal ) && "$stage" == v ]]; then
        source=vs_pick.sc
      elif [[ "$program" == terrain_layers && "$stage" == v ]]; then
        source=vs_terrain.sc
      elif [[ ( "$program" == placed || "$program" == skin ) && "$stage" == f ]]; then
        source=fs_mesh.sc
      fi
      "$shaderc" -f "$sources/$source" -o "$output/$backend/${stage}s_$program.bin" \
        --type "$stage" --platform "$platform" --profile "$profile" \
        --varyingdef "$sources/$varying" -i "$bgfx_src"
    done
  done
done
