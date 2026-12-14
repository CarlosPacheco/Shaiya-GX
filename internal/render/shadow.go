package render

import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// ShadowMap implements the original actor silhouette capture and projected
// alpha pass (0x5484e0..0x548f70, native_render_shaders projected_shadow_ps).
// Each camera pass owns the capture sampled by its projected shadow.
const ShadowTiles = 16

type ShadowMap struct {
	dx11Capture   func(func()) error
	dx11Close     func()
	dx11Vertices  []Vertex
	tiles         [ShadowTiles - 1]*ShadowMap
	actorSkin     SkinCrowd
	native, spare *vulkan.Frame
	silhouette    *Texture
}

func (s *Scene3D) NewShadowMap() (*ShadowMap, error) {

	if s.UsesDX11() {
		return s.dx11NewShadow()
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

			if scene.UsesDX11() {
				scene.dx11Error = err
			} else {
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

	packed, _ := k.DrawCrowdIndirect(s, &m.actorSkin, groups, instances, palettes, 1)
	return packed
}

func (m *ShadowMap) CaptureScene(scene *Scene3D, draw func()) {

	if m.dx11Capture != nil {
		if err := m.dx11Capture(draw); err != nil {
			scene.dx11Error = err
		}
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
	if m.dx11Capture != nil {
		m.projectDX11(s, projector, v, idx, opacity, material, .5)
		return
	}
	m.projectVulkan(s, projector, v, idx, opacity, material, .5)
}

func (m *ShadowMap) projectVulkan(s *Scene3D, projector M4, vertices []Vertex, indices []uint32, opacity float32, material *Texture, cutoff float32) {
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
	if m == nil {
		return
	}
	for _, tile := range m.tiles {
		tile.Delete()
	}
	if m.dx11Capture != nil {
		m.dx11Close()
		*m = ShadowMap{}
		return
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

func (m *ShadowMap) projectDX11(s *Scene3D, projector M4, vertices []Vertex, indices []uint32, opacity float32, material *Texture, cutoff float32) {
	if s.dx11Error != nil || m.silhouette == nil || len(vertices) == 0 || len(indices) == 0 {
		return
	}
	m.dx11Vertices = append(m.dx11Vertices[:0], vertices...)
	for i := range m.dx11Vertices {
		vertex := &m.dx11Vertices[i]
		x, y, z := vertex.Pos[0], vertex.Pos[1], vertex.Pos[2]
		qx := x*projector[0] + y*projector[4] + z*projector[8] + projector[12]
		qy := x*projector[1] + y*projector[5] + z*projector[9] + projector[13]
		qw := x*projector[3] + y*projector[7] + z*projector[11] + projector[15]
		vertex.UV2 = vertex.UV
		vertex.UV = [2]float32{qx/qw*.5 + .5, .5 - qy/qw*.5}
	}
	mesh, err := s.dx11Mesh(m.dx11Vertices, indices)
	if err != nil {
		s.dx11Error = err
		return
	}
	defer mesh.Delete()
	ref := float32(-1)
	if material != nil {
		ref = cutoff
	}
	s.submitDX11Model(mesh, m.silhouette, Identity(), dx11ModelStyle{
		tint: [4]float32{0, 0, 0, opacity}, alphaRef: ref, blend: true, shadowMode: 2, lightmap: material,
	})
}
