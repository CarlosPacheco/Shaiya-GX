package render

import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// SkinVertex is the GPU layout of a skinned vertex. Legacy meshes use two
// influences, with the third weight set to zero.
type SkinVertex struct {
	Pos, Normal                       V3
	UV                                [2]float32
	Weight, SecondWeight, ThirdWeight float32
	Bone0, Bone1, Bone2               uint8
}

func (v SkinVertex) Influences() (bones [3]int, weights [3]float32) {
	return [3]int{int(v.Bone0), int(v.Bone1), int(v.Bone2)},
		[3]float32{v.Weight, v.SecondWeight, v.ThirdWeight}
}

// StealthOpacity gives concealment its subtle fade while preserving original colors.
// Native texture factor replaces the authored texture alpha; multiplying
// that alpha made otherwise opaque clothing disappear.
const StealthOpacity float32 = .65

// GhostOpacity is the spirit of a dead player: Game.exe 0x414fb0 draws state-2
// characters with texture factor 0x64FFFFFF, an alpha of 100/255.
const GhostOpacity float32 = 100.0 / 255

const MaxBones = 256 // EP5 bone indices occupy one byte.
const skinVertexStride = int(unsafe.Sizeof(SkinVertex{}))

// SkinMesh is a skinned triangle list.
type SkinMesh struct {
	alternate   interface{ Close() } // Direct3D 11 buffers
	vulkan      *vulkan.Mesh
	Count       int32
	vertexCount int
}

func NewVulkanSkinMesh(d *vulkan.Device, vertices []SkinVertex, indices []uint32) (*SkinMesh, error) {
	mesh := &SkinMesh{vertexCount: len(vertices)}
	if len(vertices) == 0 || len(indices) == 0 {
		return mesh, nil
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*skinVertexStride)
	native, err := d.NewSkinMesh(data, indices)
	if err != nil {
		return nil, err
	}
	mesh.Count, mesh.vulkan = int32(len(indices)), native
	return mesh, nil
}

func (m *SkinMesh) Delete() {
	if m == nil {
		return
	}
	if m.alternate != nil {
		m.alternate.Close()
	}
	if m.vulkan != nil {
		m.vulkan.Close()
	}
	*m = SkinMesh{}
}

// Skinner draws skinned meshes with the shared fragment stage.
type Skinner struct {
	dx11Close                            func()
	dx11Crowd                            func(*Scene3D, []SkinGroup, []SkinInstance, *CrowdPalettes, float32) (int, error)
	dx11Palette                          func([]M4) error
	dx11Draw                             func(*SkinMesh, *Texture, M4, dx11SceneState, float32, float32, bool) error
	nativeAmbient, nativeFade            float32
	nativePalette                        int
	uniformWorld, uniformView, uniformVP M4
	camera                               *Scene3D
	view, projection                     M4
	opacity                              float32
}

func NewVulkanSkinner() *Skinner {
	return &Skinner{}
}

// CrowdInstancing reports whether this program can read batched poses.
func (k *Skinner) CrowdInstancing() bool { return true }

// Begin binds the program with the scene's camera, light and fog.
func (k *Skinner) Begin(s *Scene3D, ambient float32) {

	k.camera = s
	k.view, k.projection = s.View, s.depthProjection(s.Proj)
	k.nativeAmbient, k.opacity, k.nativeFade, k.nativePalette = ambient, 1, 0, 0
}

// SetPose uploads the per-bone skin matrices (B*F, row-vector).
func (k *Skinner) SetPose(world M4, bones []M4) {
	k.SetWorld(world)
	k.SetPalette(bones)
}

// SetWorld sets the transforms shared by all parts of an actor.
func (k *Skinner) SetWorld(world M4) {
	mv := k.camera.modelView(world)
	mvp := mv.Mul(k.projection)
	k.uniformWorld, k.uniformView, k.uniformVP = world, mv, mvp
}

// SetPalette selects the inverse-bind palette for subsequent parts.
func (k *Skinner) SetPalette(bones []M4) {
	n := min(len(bones), MaxBones)
	if k.dx11Palette != nil {
		if k.camera.dx11Error == nil {
			k.camera.dx11Error = k.dx11Palette(bones[:n])
		}
		return
	}

	k.nativePalette = k.camera.vulkanFrame.AddSkinPalette(skinPaletteMatrices(bones[:n]))
}

func (k *Skinner) Delete() {
	if k.dx11Close != nil {
		k.dx11Close()
		k.dx11Close = nil
	}
}

func (k *Skinner) Draw(m *SkinMesh, t *Texture, alphaRef float32) {
	k.draw(m, t, alphaRef, false)
}

// DrawTwoSided preserves D3DCULL_NONE for thin character surfaces.
func (k *Skinner) DrawTwoSided(m *SkinMesh, t *Texture, alphaRef float32) {
	k.draw(m, t, alphaRef, true)
}

func (k *Skinner) draw(m *SkinMesh, t *Texture, alphaRef float32, twoSided bool) {
	if m.Count == 0 {
		return
	}
	if k.dx11Draw != nil {
		if k.camera.dx11Error == nil {
			state := k.camera.dx11State(k.uniformWorld, k.uniformView, k.nativeAmbient, true, true)
			state.corpseFade, state.replaceAlpha = k.nativeFade, true
			state.shadow = k.camera.Shadow
			k.camera.dx11Error = k.dx11Draw(m, t, k.uniformVP, state, alphaRef, k.opacity, twoSided)
		}
		return
	}

	k.drawVulkan(m, t, alphaRef, twoSided)
}

// SetAmbient selects a part's native lighting. Cloak shoulders disable D3D
// lighting and therefore use their texture at full brightness.
func (k *Skinner) SetAmbient(ambient float32) {

	k.nativeAmbient = ambient
}

// SetOpacity applies a scoped ghost alpha; Begin restores opaque drawing.
func (k *Skinner) SetOpacity(alpha float32) {
	k.opacity = alpha
}

// SetCorpseFade keeps depth writes and opaque drawing, with no blending pass.
func (k *Skinner) SetCorpseFade(fade float32) {
	fade = min(1, max(0, fade))

	k.nativeFade = fade
}
