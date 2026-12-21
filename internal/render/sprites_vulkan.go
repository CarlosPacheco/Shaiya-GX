package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// NewVulkanSprites uses GX's usual sprite batching with a Vulkan frame target.
// The caller owns the target and any textures sent to it.
func (s *Sprites) SetVulkanFrame(frame *vulkan.Frame) {
	if frame != s.vulkanFrame {
		s.vulkanHoverPrevious = s.vulkanFrame
	}
	s.vulkanFrame = frame
}

func NewVulkanSprites(maxQuads int, frame *vulkan.Frame) *Sprites {
	return &Sprites{cap: maxQuads, nameDepth: -1, vulkanFrame: frame}
}
