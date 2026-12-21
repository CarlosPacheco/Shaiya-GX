package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// UploadVulkanTerrainLayerBlocks stores one unfiltered byte of layer bits per block.
func UploadVulkanTerrainLayerBlocks(d *vulkan.Device, side int, blocks []byte) (*Texture, error) {
	texture, err := d.NewTerrainBitsTexture(uint32(side), blocks)
	if err != nil {
		return nil, err
	}
	return &Texture{W: side, H: side, vulkan: texture}, nil
}
