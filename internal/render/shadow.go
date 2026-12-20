package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"
import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// ShadowMap implements the original actor silhouette capture and projected
// alpha pass (0x5484e0..0x548f70, native_render_shaders projected_shadow_ps).
// Each camera pass owns the capture sampled by its projected shadow.
const ShadowTiles = 16

type ShadowMap struct {
	tiles         [ShadowTiles - 1]*ShadowMap
	actorSkin     SkinCrowd
	native, spare *vulkan.Frame
	silhouette    *Texture

	// OpenGL 3.3 state.
	dx11Capture func(func()) error
	dx11Close func()
	dx11Vertices []Vertex
	bytes uint64
	fbo uint32
	depth uint32
	color uint32
	prog uint32
	receiver *Mesh
}

func (s *Scene3D) NewShadowMap() (*ShadowMap, error) {
	if gl.Active() {
		return NewShadowMap()
	}

	frame, err := s.vulkanFrame.Device().NewShadowFrame(256)
	if err != nil {
		return nil, err
	}
	return &ShadowMap{native: frame}, nil
}

// Tile lazily allocates a silhouette target for an additional actor.
func (m *ShadowMap) Tile(scene *Scene3D, index int) *ShadowMap {
	if m.tiles[index] == nil {
		tile, err := scene.NewShadowMap()
		if err != nil {

			if scene.vulkanFrame != nil {
				scene.vulkanFrame.RecordError(err)
			}

			return nil
		}
		m.tiles[index] = tile
	}
	return m.tiles[index]
}

// DrawActorSkin submits one detailed caster's prepared skin to its tile.
func (m *ShadowMap) DrawActorSkin(k *Skinner, s *Scene3D, groups []SkinGroup, instances []SkinInstance, palettes *CrowdPalettes) bool {
	if gl.Active() {
		return false // the shadow tile draws this caster one part at a time
	}

	packed, _ := k.DrawCrowdIndirect(s, &m.actorSkin, groups, instances, palettes, 1)
	return packed
}

func (m *ShadowMap) CaptureScene(scene *Scene3D, draw func()) {
	if gl.Active() {
		m.Capture(draw)
		return
	}

	previous := scene.vulkanFrame
	native := m.native
	if scene.vulkanSlot != 0 {
		if m.spare == nil {
			var err error
			m.spare, err = previous.Device().NewShadowFrame(256)
			if err != nil {
				previous.RecordError(err)
				return
			}
		}
		native = m.spare
	}
	scene.vulkanFrame = native
	defer func() { scene.vulkanFrame = previous }()
	native.Reset()
	draw()
	image, err := previous.QueueTexture(native, [4]float32{})
	if err != nil {
		previous.RecordError(err)
		return
	}
	if m.silhouette == nil || m.silhouette.vulkan != image {
		m.silhouette = &Texture{W: 256, H: 256, vulkan: image}
	}
}

func (m *ShadowMap) Project(s *Scene3D, projector M4, v []Vertex, idx []uint32, opacity float32) {
	m.ProjectMasked(s, projector, v, idx, opacity, nil)
}

// ProjectMasked applies the same alpha cutoff as the receiver's material.
func (m *ShadowMap) ProjectMasked(s *Scene3D, projector M4, v []Vertex, idx []uint32, opacity float32, material *Texture) {
	m.projectVulkan(s, projector, v, idx, opacity, material, .5)
}

func (m *ShadowMap) projectVulkan(s *Scene3D, projector M4, vertices []Vertex, indices []uint32, opacity float32, material *Texture, cutoff float32) {
	if gl.Active() {
		m.projectMasked(s, projector, vertices, indices, opacity, material, cutoff)
		return
	}
	if m.silhouette == nil || len(vertices) == 0 || len(indices) == 0 {
		return
	}
	style := vulkanSceneStyle{mode: 11, alphaRef: -1, tint: [4]float32{0, 0, 0, opacity}, projector: projector}
	style.textures[0], style.textures[1] = m.silhouette, material
	if material != nil {
		style.alphaRef = cutoff
	}
	uniforms := s.vulkanUniforms(Identity(), s.View, s.View.Mul(s.depthProjection(s.Proj)), style, true)
	raster := vulkan.MeshRaster{Blend: vulkan.MeshAlpha, DepthTest: true, ReverseZ: s.ReverseDepth, DepthBias: -1}
	if s.ReverseDepth {
		raster.DepthBias = 1
	}
	if textures, ok := s.vulkanMaterial(style.textures); ok {
		data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*vertexSize)
		s.vulkanFrame.AddStreamedMesh(data, indices, uniforms, textures, raster)
		drawCalls++
	}
}

func (m *ShadowMap) Delete() {
	if gl.Active() {
		m.DeleteGL()
		return
	}
	if m == nil {
		return
	}
	for _, tile := range m.tiles {
		tile.Delete()
	}
	if m.native != nil {
		m.actorSkin.Delete()
		m.native.Close()
		if m.spare != nil {
			m.spare.Close()
		}
	}
	*m = ShadowMap{}
}
