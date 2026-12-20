package platform

// RendererChoices returns the API choices available on this platform in
// startup preference order. macOS has no Vulkan driver: it always runs OpenGL.
func RendererChoices() []RendererPreference {
	return []RendererPreference{RendererAuto, RendererOpenGL}
}

// PlatformRenderer is the API this platform runs, whatever was asked for.
func PlatformRenderer(RendererPreference) RendererPreference { return RendererOpenGL }
