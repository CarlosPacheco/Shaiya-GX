//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <bgfx/c99/bgfx.h>
#include "views.h"
#include "fog.h"

static bgfx_uniform_handle_t gx_terrain_uniform(uint8_t index) {
	static const char *names[] = { "s_mask", "s_tile", "s_lightmap", "s_blocks", "u_terrain", "u_terrainHalo" };
	return bgfx_create_uniform(names[index], index < 4 ? BGFX_UNIFORM_TYPE_SAMPLER : index == 4 ? BGFX_UNIFORM_TYPE_VEC4 : BGFX_UNIFORM_TYPE_MAT4, 1);
}

static void gx_terrain_submit(bgfx_view_id_t view, bgfx_program_handle_t program, const bgfx_uniform_handle_t *uniforms,
                              bgfx_vertex_buffer_handle_t vertices, bgfx_index_buffer_handle_t indices,
                              uint32_t count, const bgfx_texture_handle_t *textures,
                              const float *settings, bool first, bool reverseDepth,
                              const bgfx_uniform_handle_t *fogUniforms, const float *fog) {
	gx_set_fog(fogUniforms, fog, true, view == GX_VIEW_REFLECTION);
	uint32_t clamp = BGFX_SAMPLER_U_CLAMP | BGFX_SAMPLER_V_CLAMP;
	uint32_t nearest = BGFX_SAMPLER_MIN_POINT | BGFX_SAMPLER_MAG_POINT;
	bgfx_set_texture(0, uniforms[0], textures[0], clamp | BGFX_SAMPLER_MIP_POINT);
	bgfx_set_texture(1, uniforms[1], textures[1], BGFX_SAMPLER_MIP_POINT);
	bgfx_set_texture(2, uniforms[2], textures[2], clamp | BGFX_SAMPLER_MIP_POINT);
	bgfx_set_texture(3, uniforms[3], textures[3], clamp | nearest);
	bgfx_set_uniform(uniforms[4], settings, 1);
	bgfx_set_vertex_buffer(0, vertices, 0, UINT32_MAX);
	bgfx_set_index_buffer(indices, 0, count);
	uint64_t state = BGFX_STATE_WRITE_RGB | BGFX_STATE_MSAA;
	state |= reverseDepth ? BGFX_STATE_DEPTH_TEST_GEQUAL : BGFX_STATE_DEPTH_TEST_LEQUAL;
	state |= first ? BGFX_STATE_WRITE_Z
	               : BGFX_STATE_BLEND_FUNC(BGFX_STATE_BLEND_SRC_ALPHA, BGFX_STATE_BLEND_INV_SRC_ALPHA);
	bgfx_set_state(state, 0);
	bgfx_submit(view, program, 0, BGFX_DISCARD_ALL);
}

static void gx_terrain_halo(bgfx_view_id_t view, bgfx_program_handle_t program, const bgfx_uniform_handle_t *uniforms,
                            bgfx_vertex_buffer_handle_t vertices, bgfx_index_buffer_handle_t indices,
                            uint32_t count, bgfx_texture_handle_t texture, const float *settings, const float *projector,
                            const bgfx_uniform_handle_t *fogUniforms, const float *fog) {
	gx_set_fog(fogUniforms, fog, true, view == GX_VIEW_REFLECTION);
	bgfx_set_texture(0, uniforms[0], texture, BGFX_SAMPLER_U_CLAMP | BGFX_SAMPLER_V_CLAMP);
	bgfx_set_uniform(uniforms[4], settings, 1);
	bgfx_set_uniform(uniforms[5], projector, 1);
	bgfx_set_vertex_buffer(0, vertices, 0, UINT32_MAX);
	bgfx_set_index_buffer(indices, 0, count);
	bgfx_set_state(BGFX_STATE_WRITE_RGB | BGFX_STATE_MSAA | BGFX_STATE_DEPTH_TEST_EQUAL |
	               BGFX_STATE_BLEND_FUNC(BGFX_STATE_BLEND_SRC_ALPHA, BGFX_STATE_BLEND_ONE), 0);
	bgfx_submit(view, program, 0, BGFX_DISCARD_ALL);
}
*/
import "C"

import (
	"fmt"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"unsafe"

	gximage "github.com/Spelunkern/Shaiya-GX/internal/data/image"
)

type Terrain struct {
	device        *Device
	program       C.bgfx_program_handle_t
	uniforms      [6]C.bgfx_uniform_handle_t
	white         *Texture
	halo          *Texture
	haloCenter    render.V3
	haloProjector render.M4
}

func (d *Device) NewTerrain(vertex, fragment []byte) (*Terrain, error) {
	program, err := createProgram(vertex, fragment)
	if err != nil {
		return nil, err
	}
	white, err := d.UploadTexture(gximage.Texture{RGBA: &gximage.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 255}}})
	if err != nil {
		C.bgfx_destroy_program(program)
		return nil, err
	}
	t := &Terrain{device: d, program: program, white: white}
	for i := range t.uniforms {
		t.uniforms[i] = C.gx_terrain_uniform(C.uint8_t(i))
		if t.uniforms[i].idx == invalidHandle {
			t.Close()
			return nil, fmt.Errorf("bgfx could not create terrain uniforms")
		}
	}
	return t, nil
}

func (t *Terrain) Close() {
	if t == nil || t.white == nil {
		return
	}
	t.white.Close()
	t.white = nil
	for _, uniform := range t.uniforms {
		if uniform.idx == invalidHandle {
			break
		}
		C.bgfx_destroy_uniform(uniform)
	}
	C.bgfx_destroy_program(t.program)
}

type TerrainLayer struct {
	Mask, Tile *Texture
	TileSize   float32
	LayerBit   byte
}

// Draw submits terrain layers in the authored order. Block texture red
// samples store the original 8-bit layer flags as normalized color.
func (t *Terrain) Draw(mesh *Mesh, layers []TerrainLayer, lightmap, blocks *Texture) error {
	if mesh == nil || mesh.count == 0 || mesh.vertices.idx == invalidHandle {
		return fmt.Errorf("invalid bgfx terrain mesh")
	}
	if lightmap == nil {
		lightmap = t.white
	}
	blockSide := 0
	if blocks == nil {
		blocks = t.white
	} else {
		blockSide = blocks.width
	}
	for i, layer := range layers {
		if layer.Mask == nil || layer.Tile == nil || layer.TileSize <= 0 {
			return fmt.Errorf("invalid bgfx terrain layer %d", i)
		}
		textures := [4]C.bgfx_texture_handle_t{layer.Mask.handle, layer.Tile.handle, lightmap.handle, blocks.handle}
		alphaRef, bit := C.float(7.5/255), C.float(layer.LayerBit)
		if i == 0 {
			alphaRef, bit = -1, 0
		}
		settings := [4]C.float{C.float(layer.TileSize), alphaRef, bit, C.float(blockSide)}
		view := t.device.worldView()
		C.gx_terrain_submit(view, t.program, &t.uniforms[0], mesh.vertices, mesh.indices, C.uint32_t(mesh.count), &textures[0], &settings[0], C.bool(i == 0), C.bool(t.device.reverseDepth), &t.device.fog[0], t.device.fogForView(view))
	}
	return nil
}

func (t *Terrain) drawHalo(section fieldTerrainSection) {
	const reach = 16
	x, z := t.haloCenter[0], t.haloCenter[2]
	if t.halo == nil || section.maximum[0] < x-reach || section.minimum[0] > x+reach ||
		section.maximum[2] < z-reach || section.minimum[2] > z+reach {
		return
	}
	view := t.device.worldView()
	settings := [4]C.float{-1, C.float(x), C.float(z), reach}
	mesh := section.mesh
	C.gx_terrain_halo(view, t.program, &t.uniforms[0], mesh.vertices, mesh.indices, C.uint32_t(mesh.count),
		t.halo.handle, &settings[0], (*C.float)(unsafe.Pointer(&t.haloProjector[0])), &t.device.fog[0], t.device.fogForView(view))
}
