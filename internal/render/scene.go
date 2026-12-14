package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// Scene3D holds the per-frame camera and draw state.
type Scene3D struct {
	dx11CopyColor       func(ScreenRegion, *Texture) (*Texture, error)
	dx11NewWater        func(int, int) (*WaterTarget, error)
	dx11NewShadow       func() (*ShadowMap, error)
	dx11Capture         func(int, int, func()) (*Texture, error)
	dx11InstanceData    []dx11Instance
	dx11Viewport        func(int, int, int, int, func()) error
	dx11Clear           func([4]float32) error
	dx11Mesh            func([]Vertex, []uint32) (*Mesh, error)
	dx11Sky             bool
	dx11Instances       []M4
	dx11TerrainOverlays func(*Mesh, []TerrainSplat, *Texture, *Texture, M4, dx11SceneState, []TerrainRange) (bool, error)
	dx11Terrain         func(*Mesh, TerrainSplat, *Texture, *Texture, M4, dx11SceneState, bool, []TerrainRange) error
	dx11Ranges          []TerrainRange
	dx11PackedGeometry  bool
	dx11MapBatch        func(*Scene3D, *MapBatch, bool) error
	dx11Model           func(*Mesh, *Texture, M4, dx11ModelStyle) error
	dx11EffectQueue     func(*Scene3D, *Mesh, *Texture, []M4, [][4]float32, int32, int32, bool) bool
	dx11EffectFlush     func(*Scene3D)
	dx11SceneClose      func()
	dx11Error           error
	dx11Glow            func(int) error
	LimitCrowdUploads   bool

	HideMapEffects                     bool
	TemporalJitter                     [2]float32
	StaticObjectLOD                    bool
	GeometryReduction                  int // 0 high, 1 medium, 2 low
	ViewportW, ViewportH               int
	Occlusion                          *TerrainOcclusion
	occlusionWorlds                    []M4
	occlusionColors                    [][4]float32
	HideWeaponEffects                  bool
	ReverseDepth                       bool
	cameraView                         M4
	cameraEye                          V3
	cameraValid                        bool
	projection                         M4   // current main/sky projection, combined before vertex transformation
	Shadow                             bool // native black silhouette capture, preserving texture alpha
	effectStream                       *Mesh
	effectPass                         effectPassState
	terrainHalo                        terrainHalo
	View, Proj, SkyProj                M4
	LightDir                           V3
	SunMatrix                          M4
	SunStrength                        float32
	sunCapture                         bool
	sunBias                            float32
	Ambient                            float32
	CharacterAmbient                   float32 // optional UI preview fill; zero keeps native character lighting
	FogColor                           V3
	FogStart, FogEnd                   float32
	ClipPlane                          [4]float32 // world-space half-plane; zero disables clipping
	CullProjection                     M4         // optional cropped reflection frustum
	WaterReflection                    *WaterTarget
	WaterNormals                       [2]*Texture
	WaterTime                          float32
	WaterBelow                         bool
	waterBackground                    *Texture
	vulkanFrame, vulkanMapPackingFrame *vulkan.Frame
	vulkanSlot                         int
	vulkanRaster                       vulkan.MeshRaster
	vulkanInstances                    []M4
	vulkanInstanceTransforms           []vulkan.MeshInstance
	vulkanTerrainRanges                []TerrainRange
	vulkanEffects                      vulkanEffectBatch
}

// Begin establishes D3D depth range and two-sided drawing. World meshes
// scope back-face culling only for proven coincident front/back surfaces.
func (s *Scene3D) Begin() {
	s.projection = s.depthProjection(s.Proj)
	if s.dx11Model != nil {
		return
	}

	s.vulkanRaster = vulkan.MeshRaster{DepthTest: true, DepthWrite: true, ReverseZ: s.ReverseDepth && !s.Shadow}
}

// End restores the 2D state.
func (s *Scene3D) End() {

}

// DrawSolid draws a static coloured surface with the world's depth and fog.
func (s *Scene3D) DrawSolid(m *Mesh, tint [4]float32) {
	id := Identity()
	if s.UsesDX11() {
		s.submitDX11Model(m, nil, id, dx11ModelStyle{tint: tint, alphaRef: -1})
		return
	}

	s.queueVulkan(m, id, vulkanSceneStyle{mode: 5, alphaRef: -1, tint: tint})
}

// DrawWater is the native WTR flipbook surface: tiled albedo * ARGB,
// alpha blending, fog and read-only scene depth.
func (s *Scene3D) DrawWater(m *Mesh, t *Texture, tileSize float32, tint [4]float32) {
	id := Identity()
	if s.UsesDX11() {
		style := dx11ModelStyle{tint: tint, alphaRef: -1, blend: true, tileSize: max(tileSize, 1)}
		if target := s.WaterReflection; target != nil && target.Ready() {
			style.reflection, style.reflectionWeight = target.nativeTexture, .1
			style.waterBackground = s.waterBackground
			style.waterNormals, style.waterTime, style.waterBelow = s.WaterNormals, s.WaterTime, s.WaterBelow
			if s.WaterBelow {
				style.reflectionWeight = .5
			}
		}
		s.submitDX11Model(m, t, id, style)
		return
	}

	style := vulkanSceneStyle{mode: 6, tile: tileSize, tint: tint, blend: vulkan.MeshAlpha, noDepthWrite: true}
	style.textures[0] = t
	if target := s.WaterReflection; target != nil && target.nativeTexture != nil {
		style.textures[3], style.waterFlags[0] = target.nativeTexture, 1
		w, h := s.vulkanFrame.Size()
		style.waterViewport = [4]float32{0, 0, float32(w), float32(h)}
		if s.WaterBelow {
			style.waterFlags[2] = 1
		}
		if (s.WaterBelow || s.waterBackground != nil) && s.WaterNormals[0] != nil && s.WaterNormals[1] != nil {
			style.textures[4] = s.waterBackground
			style.textures[5], style.textures[6] = s.WaterNormals[0], s.WaterNormals[1]
			style.waterTime, style.waterFlags[1] = s.WaterTime, 1
		}
	}
	s.queueVulkan(m, id, style)
}

// DrawModel draws a mesh with texture * clamped Gouraud diffuse.
func (s *Scene3D) DrawModel(m *Mesh, t *Texture, world M4, alphaRef float32, blend bool) {
	s.drawModel(m, t, world, alphaRef, blend, true)
}

// DrawEquipment uses the clockwise front faces of the native rigid item pass.
func (s *Scene3D) DrawEquipment(m *Mesh, t *Texture, world M4, alphaRef float32, blend bool) {
	if s.UsesDX11() {
		if !s.meshOccluded(m, world) {
			s.submitDX11Model(m, t, world, dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, alphaRef: alphaRef, blend: blend, lit: true, cullBack: true})
		}
		return
	}

	s.drawVulkanModel(m, t, world, alphaRef, blend, true, true)
}

func (s *Scene3D) drawModel(m *Mesh, t *Texture, world M4, alphaRef float32, blend, lit bool) {
	if s.meshOccluded(m, world) {
		return
	}
	s.drawVisibleModel(m, t, world, alphaRef, blend, lit)
}

func (s *Scene3D) drawVisibleModel(m *Mesh, t *Texture, world M4, alphaRef float32, blend, lit bool) {
	if s.dx11Model != nil {
		s.submitDX11Model(m, t, world, dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, alphaRef: alphaRef, blend: blend, lit: lit})
		return
	}

	s.drawVulkanModel(m, t, world, alphaRef, blend, lit, false)
}

// DrawTerrainLayer draws one layer pass: first opaque, later alpha-blended.
func (s *Scene3D) DrawTerrainLayer(m *Mesh, layer TerrainSplat, light, layerBlocks *Texture, first bool) {
	if s.dx11Terrain != nil {
		s.submitDX11Terrain(m, layer, light, layerBlocks, first, nil)
		return
	}

	s.queueVulkanTerrain(m, layer, light, layerBlocks, first, nil)
}

// DrawLightmap multiplies the frame by the terrain lightmap.
func (s *Scene3D) DrawLightmap(m *Mesh, lm *Texture) {
	id := Identity()

	style := vulkanSceneStyle{mode: 2, blend: vulkan.MeshMultiply}
	style.textures[0] = lm
	s.queueVulkan(m, id, style)
}

// SetWrap sets a texture's addressing (terrain tiles repeat).
func (t *Texture) SetWrap(repeat bool) {
	if t != nil {
		t.repeat = repeat
	}
}

// BeginSky switches to the sky projection (near 10, far 100000) without
// depth; EndSky restores the scene projection and depth.
func (s *Scene3D) BeginSky() {
	s.projection = s.depthProjection(s.SkyProj)
	if s.UsesDX11() {
		s.dx11Sky = true
		return
	}

	s.vulkanRaster.DepthTest, s.vulkanRaster.DepthWrite = false, false
}

func (s *Scene3D) EndSky() {
	s.projection = s.depthProjection(s.Proj)
	if s.UsesDX11() {
		s.dx11Sky = false
		return
	}

	s.vulkanRaster.DepthTest, s.vulkanRaster.DepthWrite = true, true
}

// DrawUnlit draws texture * (1,1,1,alpha) with alpha blending.
func (s *Scene3D) DrawUnlit(m *Mesh, t *Texture, world M4, alpha float32, uvOff [2]float32) {
	s.DrawUnlitTint(m, t, world, [4]float32{1, 1, 1, alpha}, uvOff)
}

func (s *Scene3D) DrawUnlitTint(m *Mesh, t *Texture, world M4, tint [4]float32, uvOff [2]float32) {
	if s.UsesDX11() {
		s.submitDX11Model(m, t, world, dx11ModelStyle{tint: tint, alphaRef: -1, blend: true, uvOffset: uvOff})
		return
	}

	style := vulkanSceneStyle{mode: 3, blend: vulkan.MeshAlpha, tint: tint, uv: uvOff}
	style.textures[0] = t
	s.queueVulkan(m, world, style)
}

// DrawLightmapped draws DG geometry: texture * lightmap (clamp), unlit.
func (s *Scene3D) DrawLightmapped(m *Mesh, t, lm *Texture) {
	s.drawLightmapped(m, t, lm, false)
}

func (s *Scene3D) drawLightmapped(m *Mesh, t, lm *Texture, visible bool) {
	if !visible && s.meshOccluded(m, Identity()) {
		return
	}
	id := Identity()
	if s.UsesDX11() {
		s.submitDX11Model(m, t, id, dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, alphaRef: NativeWorldAlphaRef(true), lightmap: lm})
		return
	}

	style := vulkanSceneStyle{mode: 4, alphaRef: NativeWorldAlphaRef(true)}
	style.textures[0], style.textures[1] = t, lm
	s.queueVulkan(m, id, style)
}

// DrawTinted draws texture*tint unlit. blend: alpha blending; additive:
// SRCALPHA/ONE. Blended draws do not write depth.
func (s *Scene3D) DrawTinted(m *Mesh, t *Texture, world M4, tint [4]float32, blend, additive bool) {
	if t == nil {
		return
	}

	style := vulkanSceneStyle{mode: 3, tint: tint, noDepthWrite: blend}
	style.textures[0] = t
	if s.UsesDX11() {
		s.submitDX11Model(m, t, world, dx11ModelStyle{tint: tint, alphaRef: -1, blend: blend, additive: additive})
		return
	}
	if blend {
		style.blend = vulkan.MeshAlpha
		if additive {
			style.blend = vulkan.MeshAdditive
		}
	}
	s.queueVulkan(m, world, style)
}

// SetCameraView retains the eye independently of the rounded view translation.
func (s *Scene3D) SetCameraView(eye, target, up V3) {
	s.View = LookAtLH(eye, target, up)
	s.cameraView, s.cameraEye, s.cameraValid = s.View, eye, true
}

func (s *Scene3D) modelView(world M4) M4 {
	mv := world.Mul(s.View)
	if s.cameraValid && s.View == s.cameraView {
		t := cameraRelativeTranslation(world, s.View, s.cameraEye)
		mv[12], mv[13], mv[14] = t[0], t[1], t[2]
	}
	return mv
}

func cameraRelativeTranslation(world, view M4, eye V3) (t V3) {
	// Subtract large positions before rotating, instead of cancelling two
	// separately rounded world-space dot products.
	x := float64(world[12]) - float64(eye[0])
	y := float64(world[13]) - float64(eye[1])
	z := float64(world[14]) - float64(eye[2])
	for j := range t {
		t[j] = float32(x*float64(view[j]) + y*float64(view[4+j]) + z*float64(view[8+j]))
	}
	return t
}

func jitterProjection(p M4, jitter [2]float32) M4 {
	if jitter == [2]float32{} {
		return p
	}
	for row := 0; row < 4; row++ {
		p[row*4] += jitter[0] * p[row*4+3]
		p[row*4+1] += jitter[1] * p[row*4+3]
	}
	return p
}

// VisibilityProjection matches raster jitter while the original Proj remains
// stable for input rays and UI/name anchors. Reflections/shadows stay unjittered.
func (s *Scene3D) VisibilityProjection() M4 {
	if s.CullProjection != (M4{}) {
		return s.CullProjection
	}
	if s.Shadow || s.ClipPlane != [4]float32{} {
		return s.Proj
	}
	return jitterProjection(s.Proj, s.TemporalJitter)
}

// Keep CPU projection/frustum coordinates native; invert only the GPU depth.
func (s *Scene3D) depthProjection(p M4) M4 {
	if !s.Shadow && s.ClipPlane == [4]float32{} {
		p = jitterProjection(p, s.TemporalJitter)
	}
	if s.ReverseDepth && !s.Shadow {
		for i := 0; i < 4; i++ {
			p[i*4+2] = p[i*4+3] - p[i*4+2]
		}
	}
	return p
}

// SetReverseDepth scopes depth state without rebinding the drawing program.
func (s *Scene3D) SetReverseDepth(enabled bool) {
	s.ReverseDepth = enabled
	if s.UsesDX11() {
		return
	}

	s.vulkanRaster.ReverseZ = enabled && !s.Shadow

}

// DrawModelFaded keeps cutout testing on the source texture and applies
// concealment afterward, matching the character skin alpha.
func (s *Scene3D) DrawModelFaded(m *Mesh, t *Texture, world M4, alphaRef, opacity float32) {
	s.drawModelFaded(m, t, world, alphaRef, opacity, true)
}
func (s *Scene3D) drawModelFaded(m *Mesh, t *Texture, world M4, alphaRef, opacity float32, lit bool) {
	if s.Shadow || s.meshOccluded(m, world) {
		return
	}
	if s.UsesDX11() {
		s.submitDX11Model(m, t, world, dx11ModelStyle{tint: [4]float32{1, 1, 1, opacity}, alphaRef: alphaRef, blend: true, lit: lit, replaceAlpha: true, cullBack: lit}) // unlit cloth is two-sided
		return
	}

	style := vulkanSceneStyle{
		mode: 9, lit: lit, alphaRef: alphaRef, tint: [4]float32{1, 1, 1, opacity},
		blend: vulkan.MeshAlpha, cullBack: lit,
	}
	style.textures[0] = t
	s.queueVulkan(m, world, style)
}

// DrawClothOverlay draws a decal that follows a cloak: the texture times an
// RGBA tint, alpha blended over the cloth, without writing depth.
func (s *Scene3D) DrawClothOverlay(m *Mesh, t *Texture, world M4, tint [4]float32) {
	if s.Shadow || s.meshOccluded(m, world) {
		return
	}
	if s.UsesDX11() {
		s.DrawUnlitTint(m, t, world, tint, [2]float32{})
		return
	}

	style := vulkanSceneStyle{mode: 3, blend: vulkan.MeshAlpha, tint: tint, noDepthWrite: true}
	style.textures[0] = t
	s.queueVulkan(m, world, style)
}

// DrawCloth uses a constant diffuse term, like the unlit cloak shoulder pass.
// Cutout, concealment and shadow behavior are shared with ordinary models.
func (s *Scene3D) DrawCloth(m *Mesh, t *Texture, world M4, alphaRef, opacity float32) {
	if opacity < 1 {
		s.drawModelFaded(m, t, world, alphaRef, opacity, false)
	} else {
		s.drawModel(m, t, world, alphaRef, false, false)
	}
}

type dx11SceneState struct {
	shadow                                            bool
	world                                             M4
	viewDepth, lightAmbient, fogStartColor, clipPlane [4]float32
	fogEnd, corpseFade                                float32
	lit, replaceAlpha, reverseDepth                   bool
}

type dx11Instance struct {
	transform, world M4
	viewDepth, tint  [4]float32
}

type dx11ModelStyle struct {
	waterBackground                 *Texture
	waterNormals                    [2]*Texture
	waterTime                       float32
	waterBelow                      bool
	reflection                      *Texture
	reflectionWeight                float32
	shadowMode                      uint32
	cullBack                        bool
	instances                       []dx11Instance
	scene                           dx11SceneState
	lit, replaceAlpha               bool
	effect                          bool
	effectSource, effectDestination int32
	effectRepeat                    bool
	tint                            [4]float32
	alphaRef                        float32
	blend, additive, noDepth        bool
	uvOffset                        [2]float32
	lightmap                        *Texture
	tileSize                        float32
}

func (s *Scene3D) UsesDX11() bool { return s != nil && s.dx11Model != nil }

func (s *Scene3D) DX11Error() error { return s.dx11Error }

func (s *Scene3D) ApplyDX11Glow(level int) {
	if s.dx11Error == nil && s.dx11Glow != nil && level > 0 {
		s.dx11Error = s.dx11Glow(level)
		if s.dx11Error == nil {
			drawCalls += 3
		}
	}
}

func (s *Scene3D) submitDX11Model(mesh *Mesh, texture *Texture, world M4, style dx11ModelStyle) {
	if s.dx11Error == nil {
		style.noDepth = s.dx11Sky
		if s.Shadow {
			style.shadowMode, style.blend = 1, false
		}
		view := s.modelView(world)
		style.scene = s.dx11State(world, view, s.Ambient, style.lit, !style.effect && (style.lit || style.alphaRef >= 0 || style.shadowMode == 2 || style.tileSize > 0 || texture == nil))
		style.scene.replaceAlpha = style.replaceAlpha
		s.dx11Error = s.dx11Model(mesh, texture, view.Mul(s.projection), style)
	}
}

func (s *Scene3D) dx11State(world, view M4, ambient float32, lit, fog bool) dx11SceneState {
	direction := s.LightDir.Norm().Scale(-1)
	state := dx11SceneState{
		world: world, viewDepth: [4]float32{view[2], view[6], view[10], view[14]},
		lightAmbient: [4]float32{direction[0], direction[1], direction[2], ambient},
		lit:          lit, reverseDepth: s.ReverseDepth && !s.Shadow,
	}
	if !s.dx11Sky {
		state.clipPlane = s.ClipPlane
		if fog {
			state.fogStartColor = [4]float32{s.FogColor[0], s.FogColor[1], s.FogColor[2], s.FogStart}
			state.fogEnd = s.FogEnd
		}
	}
	return state
}

func (s *Scene3D) submitDX11Instances(mesh *Mesh, texture *Texture, worlds []M4, colors [][4]float32, style dx11ModelStyle) {
	if len(worlds) == 0 || s.dx11Error != nil || mesh == nil || mesh.Count == 0 {
		return
	}
	if len(worlds) == 1 {
		if len(colors) != 0 {
			style.tint = colors[0]
		}
		s.submitDX11Model(mesh, texture, worlds[0], style)
		return
	}
	s.dx11InstanceData = s.dx11InstanceData[:0]
	for i, world := range worlds {
		view := s.modelView(world)
		tint := [4]float32{1, 1, 1, 1}
		if len(colors) != 0 {
			tint = colors[i]
		}
		s.dx11InstanceData = append(s.dx11InstanceData, dx11Instance{
			transform: view.Mul(s.projection), world: world,
			viewDepth: [4]float32{view[2], view[6], view[10], view[14]}, tint: tint,
		})
	}
	style.instances = s.dx11InstanceData
	s.submitDX11Model(mesh, texture, Identity(), style)
}
