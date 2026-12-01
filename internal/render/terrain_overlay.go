package render

import (
	"slices"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

const terrainLayerBlocksUnit = 15

const terrainLayerBlocksGLSL = `
layout(binding=15) uniform usampler2D terrainLayerBlocks;
bool terrainLayerEnabled(vec2 worldXZ, uint layerBit) {
 if (layerBit == 0u) return true;
 ivec2 block = clamp(ivec2(worldXZ / 32.0), ivec2(0), textureSize(terrainLayerBlocks, 0) - 1);
 return (texelFetch(terrainLayerBlocks, block, 0).r & layerBit) != 0u;
}
`

type TerrainSplat struct {
	Mask, Tile *Texture
	TileSize   float32
	LayerBit   uint32 // logical WLD layer slot, even when preceding masks are absent
}

// TerrainLayerBlocks holds the authored overlay selection for 32-unit blocks.
type TerrainLayerBlocks struct {
	*Texture
	blocks []byte
}

func (t *TerrainLayerBlocks) Delete() {
	if t != nil {
		t.Texture.Delete()
	}
}

func (t *TerrainLayerBlocks) rangeBits(bounds [4]float32) byte {
	if bounds == [4]float32{} {
		return 0xFF
	}
	// Include both sides of a block boundary to account for raster interpolation.
	const margin = 0.01
	x0 := max(0, min(t.W-1, int((bounds[0]-margin)/32)))
	z0 := max(0, min(t.H-1, int((bounds[1]-margin)/32)))
	x1 := max(0, min(t.W-1, int((bounds[2]+margin)/32)))
	z1 := max(0, min(t.H-1, int((bounds[3]+margin)/32)))
	var bits byte
	for z := z0; z <= z1; z++ {
		for _, block := range t.blocks[z*t.W+x0 : z*t.W+x1+1] {
			bits |= block
		}
	}
	return bits
}

// UploadTerrainLayerBlocks stores one unfiltered byte of layer bits per block.
func UploadTerrainLayerBlocks(side int, blocks []byte) *TerrainLayerBlocks {
	t := &Texture{W: side, H: side, bytes: uint64(len(blocks))}
	gl.CreateTextures(gl.TEXTURE_2D, 1, &t.ID)
	gl.TextureStorage2D(t.ID, 1, gl.R8UI, int32(side), int32(side))
	var alignment int32
	gl.GetIntegerv(gl.UNPACK_ALIGNMENT, &alignment)
	gl.PixelStorei(gl.UNPACK_ALIGNMENT, 1)
	gl.TextureSubImage2D(t.ID, 0, 0, 0, int32(side), int32(side), gl.RED_INTEGER, gl.UNSIGNED_BYTE, unsafe.Pointer(&blocks[0]))
	gl.PixelStorei(gl.UNPACK_ALIGNMENT, alignment)
	gl.TextureParameteri(t.ID, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TextureParameteri(t.ID, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	addGPUBytes(t.bytes)
	return &TerrainLayerBlocks{Texture: t, blocks: slices.Clone(blocks)}
}

// DrawTerrainSplats preserves the opaque base pass and each overlay's native
// blend and depth operations. Compatible overlays share one GL submission.
func (s *Scene3D) DrawTerrainSplats(m *Mesh, layers []TerrainSplat, light *Texture, layerBlocks *TerrainLayerBlocks, ranges int) {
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
	if len(layers) > 0 {
		s.drawCoreTerrainLayers(m, layers, layerBlocks, ranges)
	}
	s.drawTerrainHalo(m, ranges)
}

// The opaque base left the mesh, world uniforms and lightmap bound.
// Only submit ranges that can contain fragments enabled for each overlay.
func (s *Scene3D) drawCoreTerrainLayers(m *Mesh, layers []TerrainSplat, layerBlocks *TerrainLayerBlocks, ranges int) {
	gl.Uniform1f(s.uRef, 7.5/255)
	s.blend(true)
	if layerBlocks != nil {
		gl.BindTextureUnit(terrainLayerBlocksUnit, layerBlocks.ID)
		if ranges > 0 {
			s.terrainLayerBits = slices.Grow(s.terrainLayerBits[:0], ranges)[:ranges]
			for i, r := range s.terrainRanges[:ranges] {
				s.terrainLayerBits[i] = layerBlocks.rangeBits(r.Bounds)
			}
		}
	}
	for _, layer := range layers {
		counts, offsets := s.terrainCounts, s.terrainOffsets
		if layerBlocks != nil && layer.LayerBit != 0 && ranges > 0 {
			counts, offsets = s.terrainLayerCounts[:0], s.terrainLayerOffsets[:0]
			for i, bits := range s.terrainLayerBits {
				if uint32(bits)&layer.LayerBit != 0 {
					counts = append(counts, s.terrainCounts[i])
					offsets = append(offsets, s.terrainOffsets[i])
				}
			}
			s.terrainLayerCounts, s.terrainLayerOffsets = counts, offsets
			if len(counts) == 0 {
				continue
			}
		}
		gl.Uniform1f(s.uTile, layer.TileSize)
		var bit uint32
		if layerBlocks != nil {
			bit = layer.LayerBit
		}
		gl.Uniform1ui(s.uTerrainLayerBit, bit)
		gl.BindTextureUnit(0, layer.Mask.ID)
		gl.BindTextureUnit(1, layer.Tile.ID)
		if ranges == 0 {
			gl.DrawElementsWithOffset(gl.TRIANGLES, m.Count, m.indexType, 0)
		} else {
			gl.MultiDrawElementsWithOffsets(gl.TRIANGLES, &counts[0], m.indexType, &offsets[0], int32(len(counts)))
		}
		drawCalls++
	}
}
