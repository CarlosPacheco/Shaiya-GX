package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

const terrainOverlayLimit = 7

type TerrainSplat struct {
	Mask, Tile *Texture
	TileSize   float32
	LayerBit   uint32 // logical WLD layer slot, even when preceding masks are absent
}

// UploadVulkanTerrainLayerBlocks stores one unfiltered byte of layer bits per block.
func UploadVulkanTerrainLayerBlocks(d *vulkan.Device, side int, blocks []byte) (*Texture, error) {
	texture, err := d.NewTerrainBitsTexture(uint32(side), blocks)
	if err != nil {
		return nil, err
	}
	return &Texture{W: side, H: side, vulkan: texture}, nil
}

// DrawTerrainSplats preserves the opaque base pass and each overlay's native
// blend and depth operations. Compatible overlays share one submission.
func (s *Scene3D) DrawTerrainSplats(m *Mesh, layers []TerrainSplat, light, layerBlocks *Texture, ranges int) {
	if len(layers) == 0 || m == nil || m.Count == 0 {
		return
	}
	base := layers[0]
	if ranges == 0 {
		s.DrawTerrainLayer(m, base, light, nil, true)
	} else {
		s.drawTerrainRanges(m, base, light, nil, true, ranges)
	}
	layers = layers[1:]
	if !s.drawTerrainOverlays(m, layers, light, layerBlocks, ranges) {
		for _, layer := range layers {
			if ranges == 0 {
				s.DrawTerrainLayer(m, layer, light, layerBlocks, false)
			} else {
				s.drawTerrainRanges(m, layer, light, layerBlocks, false, ranges)
			}
		}
	}
	if s.dx11Terrain == nil {
		s.drawTerrainHalo(m, ranges)
	}

}

func (s *Scene3D) drawTerrainOverlays(m *Mesh, layers []TerrainSplat, light, layerBlocks *Texture, ranges int) bool {
	if len(layers) < 2 || len(layers) > terrainOverlayLimit || s.Shadow {
		return false
	}
	if s.dx11Terrain != nil {
		if s.dx11TerrainOverlays == nil || s.dx11Error != nil {
			return false
		}
		var spans []TerrainRange
		if ranges != 0 {
			spans = s.dx11Ranges[:ranges]
		}
		world := Identity()
		view := s.modelView(world)
		done, err := s.dx11TerrainOverlays(m, layers, light, layerBlocks, view.Mul(s.projection),
			s.dx11State(world, view, 1, false, true), spans)
		s.dx11Error = err
		return done || err != nil
	}

	return s.drawVulkanTerrainOverlays(m, layers, light, layerBlocks, ranges)
}

func (s *Scene3D) submitDX11Terrain(m *Mesh, layer TerrainSplat, light, blocks *Texture, first bool, ranges []TerrainRange) {
	if m != nil && m.Count != 0 && s.dx11Error == nil {
		world := Identity()
		view := s.modelView(world)
		s.dx11Error = s.dx11Terrain(m, layer, light, blocks, view.Mul(s.projection),
			s.dx11State(world, view, 1, false, true), first, ranges)
	}
}
