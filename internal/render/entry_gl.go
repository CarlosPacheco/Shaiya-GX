package render

import (
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/go-gl/glfw/v3.4/glfw"
)

// GPUName reports the OpenGL renderer and vendor strings.
func GPUName() (string, string) { return gpuRenderer, gpuVendor }

// InitWithOptions loads entry points and selects paths for the current context.
func InitWithOptions(options InitOptions) error {
	gl.ResetState()
	return initDevice(options, glfw.GetProcAddress)
}

// UploadWorld is the GL world texture entry point; world textures get
// the full mip chain (Game.exe 0x5aff00/0x5ac500).
func UploadWorld(t img.Texture) *Texture { return uploadTexture(t, true) }
