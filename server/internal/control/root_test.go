package control

import (
	"path/filepath"
	"testing"
)

func TestServerRootAcceptsPerPlatformBuildFolders(t *testing.T) {
	root := filepath.Join("srv", "GX Server")
	for _, dir := range []string{filepath.Join(root, "build"), filepath.Join(root, "build", "macos-arm64")} {
		if got := serverRoot(dir); got != root {
			t.Fatalf("serverRoot(%q) = %q, want %q", dir, got, root)
		}
	}
}
