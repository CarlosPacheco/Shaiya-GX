package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"

// SkinCrowd keeps the packed geometry of one crowd between frames.
type SkinCrowd struct{ geometry vulkan.StreamedMapGeometry }

func (b *SkinCrowd) Delete() {
	b.geometry.Close()
	*b = SkinCrowd{}
}

// DrawCrowdIndirect shares one submission between several skin groups. It
// reports false when the groups should be drawn one by one.
func (k *Skinner) DrawCrowdIndirect(s *Scene3D, b *SkinCrowd, groups []SkinGroup, instances []SkinInstance, palettes *CrowdPalettes, ambient float32) (bool, int) {
	if s.UsesDX11() {
		return false, 0
	}
	if len(groups) < 2 || s.vulkanFrame.Device().MapBatchLimit() == 0 {
		return false, 0
	}
	return true, s.drawVulkanSkinBatches(&b.geometry, groups, instances, palettes, ambient)
}

func (b *SkinCrowd) TrimVulkanGeometry() { b.geometry.Trim() }
