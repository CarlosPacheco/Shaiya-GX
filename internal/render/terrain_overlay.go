package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

const terrainOverlayLimit = 7

type TerrainSplat struct {
	Mask, Tile *Texture
	TileSize   float32
	LayerBit   uint32 // logical WLD layer slot, even when preceding masks are absent
}

// DrawTerrainSplats preserves the opaque base pass and each overlay's native
// blend and depth operations. Compatible overlays share one submission.
func (s *Scene3D) DrawTerrainSplats(m *Mesh, layers []TerrainSplat, light, layerBlocks *Texture, ranges int) {
	if len(layers) == 0 || m == nil || m.Count == 0 {
		return
	}
	drawn := 0
	if gl.Active() {
		drawn = s.drawTerrainSplatsGL(m, layers, light, layerBlocks, ranges)
	}
	if drawn == 0 {
		base := layers[0]
		if ranges == 0 {
			s.DrawTerrainLayer(m, base, light, nil, true)
		} else {
			s.drawTerrainRanges(m, base, light, nil, true, ranges)
		}
		drawn = 1
	}
	layers = layers[drawn:]
	if len(layers) != 0 && !s.drawTerrainOverlays(m, layers, light, layerBlocks, ranges) {
		for _, layer := range layers {
			if ranges == 0 {
				s.DrawTerrainLayer(m, layer, light, layerBlocks, false)
			} else {
				s.drawTerrainRanges(m, layer, light, layerBlocks, false, ranges)
			}
		}
	}

	s.drawTerrainHalo(m, ranges)

}

func (s *Scene3D) drawTerrainOverlays(m *Mesh, layers []TerrainSplat, light, layerBlocks *Texture, ranges int) bool {
	if gl.Active() {
		return false // blended one by one
	}
	if len(layers) < 2 || len(layers) > terrainOverlayLimit || s.Shadow {
		return false
	}

	return s.drawVulkanTerrainOverlays(m, layers, light, layerBlocks, ranges)
}
