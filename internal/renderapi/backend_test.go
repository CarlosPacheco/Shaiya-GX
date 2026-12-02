package renderapi

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackendSelection(t *testing.T) {
	for _, tc := range []struct {
		name, os, config string
		want             Backend
		fail, bundle     bool
	}{
		{name: "Linux default", os: "linux", want: Vulkan},
		{name: "Windows default", os: "windows", want: Direct3D11},
		{name: "Mac default", os: "darwin", want: Metal},
		{name: "Mac bundle reads external configuration", os: "darwin", config: "[Graphics]\nBackend=1", fail: true, bundle: true},
		{name: "zero selects default", os: "windows", config: "[Graphics]\nBackend=0", want: Direct3D11},
		{name: "explicit OpenGL", os: "linux", config: "[graphics]\nbackend=2 ; alternative", want: OpenGL},
		{name: "explicit DX12", os: "windows", config: "[Graphics]\nBackend=3", want: Direct3D12},
		{name: "unsupported backend", os: "linux", config: "[Graphics]\nBackend=1", fail: true},
		{name: "invalid number", os: "windows", config: "[Graphics]\nBackend=99", fail: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.config != "" {
				if err := os.WriteFile(filepath.Join(dir, ConfigName), []byte(tc.config), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.bundle {
				dir = filepath.Join(dir, "Shaiya GX.app", "Contents", "MacOS")
			}
			got, err := Load(filepath.Join(dir, "Shaiya GX"), tc.os)
			if (err != nil) != tc.fail || got != tc.want {
				t.Fatalf("Load = %v, %v; want = %v, error = %v", got, err, tc.want, tc.fail)
			}
		})
	}
}
