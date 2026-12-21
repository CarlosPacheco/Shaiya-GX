#!/usr/bin/env bash
# Shared Linux Go environment; source from repository scripts.
if [[ -x "$HOME/.local/opt/go-1.27.5/bin/go" ]]; then
  export PATH="$HOME/.local/opt/go-1.27.5/bin:$PATH"
fi
export GOTOOLCHAIN=local
if ! command -v go >/dev/null 2>&1; then
  echo 'Go 1.27.5 is required; install it or add it to PATH.' >&2
  return 1
fi
# Preserve Go's build/test caches and default CPU parallelism.

# The client is Vulkan-only; the window binding links desktop OpenGL without this tag.
export GOFLAGS="${GOFLAGS:+$GOFLAGS }-tags=vulkan"
