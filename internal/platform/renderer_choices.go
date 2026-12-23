//go:build !darwin && !windows

package platform

// RendererChoices returns the API choices available on this platform in startup preference order.
func RendererChoices() []RendererPreference {
	return []RendererPreference{RendererAuto, RendererVulkan, RendererOpenGL}
}

// PlatformRenderer is the API this platform runs: the preference itself.
func PlatformRenderer(r RendererPreference) RendererPreference { return r }
