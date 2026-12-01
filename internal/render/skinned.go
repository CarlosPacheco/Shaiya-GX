package render

import (
	"log"
	"slices"
	"strings"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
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

const skinVS = `#version 450 core
layout(location=0) in vec3 pos;
layout(location=1) in vec3 nrm;
layout(location=2) in vec2 uv;
layout(location=3) in vec3 weights;
layout(location=4) in uvec3 joints;
layout(std140, binding=0) uniform BonePalette { mat4 bones[256]; };
uniform int boneCount;
#ifdef SKIN_CROWD
struct CrowdInstance { mat4 model; mat4 modelView; mat4 modelViewProj; ivec4 palette; };
#ifdef CORE_SKIN_CROWD
#ifdef SKIN_VERTEX_ATLAS
uniform isampler2D skinInstances;
uniform sampler2D skinPalettes;
ivec4 fetchInstance(int i) { return texelFetch(skinInstances,ivec2(i&1023,i>>10),0); }
vec4 fetchPalette(int i) { return texelFetch(skinPalettes,ivec2(i&1023,i>>10),0); }
#else
uniform isamplerBuffer skinInstances;
uniform samplerBuffer skinPalettes;
ivec4 fetchInstance(int i) { return texelFetch(skinInstances,i); }
vec4 fetchPalette(int i) { return texelFetch(skinPalettes,i); }
#endif
CrowdInstance loadInstance(int id) {
 int i = id*13;
 mat4 model = mat4(intBitsToFloat(fetchInstance(i)),intBitsToFloat(fetchInstance(i+1)),intBitsToFloat(fetchInstance(i+2)),intBitsToFloat(fetchInstance(i+3)));
 mat4 view = mat4(intBitsToFloat(fetchInstance(i+4)),intBitsToFloat(fetchInstance(i+5)),intBitsToFloat(fetchInstance(i+6)),intBitsToFloat(fetchInstance(i+7)));
 mat4 proj = mat4(intBitsToFloat(fetchInstance(i+8)),intBitsToFloat(fetchInstance(i+9)),intBitsToFloat(fetchInstance(i+10)),intBitsToFloat(fetchInstance(i+11)));
 return CrowdInstance(model, view, proj, fetchInstance(i+12));
}
mat4 loadBone(int i) {
 i *= 4;
 return mat4(fetchPalette(i),fetchPalette(i+1),fetchPalette(i+2),fetchPalette(i+3));
}
#else
layout(std430, binding=4) readonly buffer CrowdInstances { CrowdInstance instances[]; };
layout(std430, binding=5) readonly buffer CrowdPalettes { mat4 crowdBones[]; };
CrowdInstance loadInstance(int i) { return instances[i]; }
mat4 loadBone(int i) { return crowdBones[i]; }
#endif
#ifdef CORE_SKIN_BATCH
layout(location=5) in uint skinGroup;
#ifdef SKIN_VERTEX_ATLAS
uniform isampler2D skinGroups;
ivec4 groupInfo(int i) { return texelFetch(skinGroups, ivec2(i&1023,i>>10), 0); }
#else
uniform isamplerBuffer skinGroups;
ivec4 groupInfo(int i) { return texelFetch(skinGroups, i); }
#endif
flat out int vSkinSlot;
flat out float vSkinAlphaRef;
mat4 skinBone(int i, int base) { return loadBone(base+i); }
#elif defined(SKIN_INDIRECT)
struct SkinMaterial { uvec2 handle; float alphaRef; float ambient; };
layout(std430, binding=6) readonly buffer CrowdMaterials { SkinMaterial materials[]; };
uniform int drawOffset;
flat out uvec2 vSkinTexture;
flat out float vSkinAlphaRef;
mat4 skinBone(int i, int base) { return crowdBones[base+i]; }
#else
uniform int crowdBase;
mat4 skinBone(int i, int base) {
	return crowdBase == 0 ? bones[i] : loadBone(base+i);
}
#endif
#else
mat4 skinBone(int i, int base) { return bones[i]; }
#endif
uniform mat4 world;
uniform mat4 worldViewProj;
uniform mat4 worldView;
uniform vec4 clipPlane;
uniform vec3 lightDir;
uniform float ambient;
uniform float actorOpacity;
out vec2 vUV;
out vec2 vUV2;
out float vDiffuse;
out float vDepth;
out vec4 vEffectColor;
void main() {
	vec4 p = vec4(pos, 1.0);
	vec3 n = nrm;
	int count = boneCount;
	int base = 0;
	float instanceFade = 0.0;
	float materialAmbient = ambient;
	mat4 model = world, mv = worldView, mvp = worldViewProj;
	#ifdef SKIN_CROWD
	#ifdef CORE_SKIN_BATCH
	ivec4 group = groupInfo(int(skinGroup));
	vSkinSlot = group.y;
	vSkinAlphaRef = intBitsToFloat(group.z);
	materialAmbient = intBitsToFloat(group.w);
	{
		CrowdInstance instance = loadInstance(group.x + gl_InstanceID);
	#elif defined(SKIN_INDIRECT)
	SkinMaterial material = materials[drawOffset+gl_DrawIDARB];
	vSkinTexture = material.handle;
	vSkinAlphaRef = material.alphaRef;
	materialAmbient = material.ambient;
	{
		CrowdInstance instance = instances[gl_BaseInstanceARB+gl_InstanceID];
	#else
	if (crowdBase != 0) {
		CrowdInstance instance = loadInstance(crowdBase-1+gl_InstanceID);
	#endif
		count = instance.palette.y;
		base = instance.palette.x;
		instanceFade = intBitsToFloat(instance.palette.z);
		model = instance.model;
		mv = instance.modelView;
		mvp = instance.modelViewProj;
	}
	#endif
	vEffectColor = vec4(instanceFade, 1.0, 1.0, actorOpacity);
	if (count > 0) {
		p = vec4(0.0); n = vec3(0.0);
		if (weights.x > 0.0) {
			mat4 b = skinBone(clamp(int(joints.x), 0, count-1), base);
			p += weights.x * (b * vec4(pos, 1.0));
			n += weights.x * (b * vec4(nrm, 0.0)).xyz;
		}
		float secondWeight = weights.y;
		if (secondWeight > 0.0) {
			mat4 b = skinBone(clamp(int(joints.y), 0, count-1), base);
			p += secondWeight * (b * vec4(pos, 1.0));
			n += secondWeight * (b * vec4(nrm, 0.0)).xyz;
		}
		if (weights.z > 0.0) {
			mat4 b = skinBone(clamp(int(joints.z), 0, count-1), base);
			p += weights.z * (b * vec4(pos, 1.0));
			n += weights.z * (b * vec4(nrm, 0.0)).xyz;
		}
	}
	vec4 local = vec4(p.xyz, 1.0);
	gl_Position = mvp * local;
	gl_ClipDistance[0] = dot(model * local, clipPlane);
	vDepth = (mv * local).z;
	vUV = uv; vUV2 = vec2(0.0);
	n = normalize((model * vec4(n, 0.0)).xyz);
	vDiffuse = clamp(materialAmbient + max(0.0, dot(n, -normalize(lightDir))), 0.0, 1.0);
}`

// SkinMesh is a skinned triangle list.
type SkinMesh struct {
	vao, vbo, ebo uint32
	Count         int32
	vertexCount   int
	indexType     uint32
	coreIndices   []uint32
	bytes         uint64
}

func NewSkinMesh(v []SkinVertex, idx []uint32) *SkinMesh {
	m := &SkinMesh{Count: int32(len(idx)), vertexCount: len(v)}
	if len(v) == 0 || len(idx) == 0 {
		return m
	}
	gl.CreateBuffers(1, &m.vbo)
	gl.NamedBufferStorage(m.vbo, len(v)*skinVertexStride, unsafe.Pointer(&v[0]), 0)
	gl.CreateBuffers(1, &m.ebo)
	var indexBytes uintptr
	m.indexType, indexBytes = uploadMeshIndices(m.ebo, idx)
	if core33 {
		m.coreIndices = slices.Clone(idx)
	}
	m.bytes = uint64(len(v)*skinVertexStride + len(idx)*int(indexBytes))
	addGPUBytes(m.bytes)
	gl.CreateVertexArrays(1, &m.vao)
	bindSkinMeshLayout(m.vao, m.vbo, m.ebo)
	return m
}

func bindSkinMeshLayout(vao, vbo, ebo uint32) {
	gl.VertexArrayVertexBuffer(vao, 0, vbo, 0, int32(skinVertexStride))
	gl.VertexArrayElementBuffer(vao, ebo)
	for i, a := range []struct {
		n   int32
		off uint32
	}{{3, 0}, {3, 12}, {2, 24}, {3, 32}} {
		gl.EnableVertexArrayAttrib(vao, uint32(i))
		gl.VertexArrayAttribFormat(vao, uint32(i), a.n, gl.FLOAT, false, a.off)
		gl.VertexArrayAttribBinding(vao, uint32(i), 0)
	}
	gl.EnableVertexArrayAttrib(vao, 4)
	gl.VertexArrayAttribIFormat(vao, 4, 3, gl.UNSIGNED_BYTE, uint32(unsafe.Offsetof(SkinVertex{}.Bone0)))
	gl.VertexArrayAttribBinding(vao, 4, 0)
}

func (m *SkinMesh) Delete() {
	if m == nil {
		return
	}
	gl.DeleteVertexArrays(1, &m.vao)
	gl.DeleteBuffers(1, &m.vbo)
	gl.DeleteBuffers(1, &m.ebo)
	removeGPUBytes(m.bytes)
	*m = SkinMesh{}
}

// Skinner draws skinned meshes with the shared fragment stage.
type Skinner struct {
	crowdOrder                                         []int
	uniformWorld, uniformView, uniformVP               M4
	camera                                             *Scene3D
	view, projection                                   M4
	palette                                            uint32
	prog                                               uint32
	uBoneCount, uWorld, uViewProj, uView, uLight, uAmb int32
	uMode, uRef, uFogColor, uFogRange                  int32
	uClipPlane                                         int32
	uOpacity                                           int32
	uCorpseFade                                        int32
	opacity                                            float32
	uCrowdBase                                         int32
	crowdTexture                                       uint32
	crowdAtlas                                         vertexTexels
	crowdBuffers                                       [2]uint32 // instance and material buffers
	crowdBytes                                         [2]uint64
	indirect                                           *Skinner
	coreCrowd                                          *Skinner
	coreCrowdTried                                     bool
	boundCrowdTextures                                 bool
	uCrowdDrawOffset                                   int32
}

func NewSkinner() (*Skinner, error) {
	vertex := skinVS
	name := "skinned meshes"
	if skinCrowdSupported {
		vertex = strings.Replace(vertex, "#version 450 core\n", "#version 450 core\n#define SKIN_CROWD\n", 1)
		if core33 {
			vertex = strings.Replace(vertex, "#define SKIN_CROWD\n", "#define SKIN_CROWD\n#define CORE_SKIN_CROWD\n", 1)
		}
		if coreVertexAtlas {
			vertex = strings.Replace(vertex, "#define CORE_SKIN_CROWD\n", "#define CORE_SKIN_CROWD\n#define SKIN_VERTEX_ATLAS\n", 1)
		}
		name = "skinned instancing"
	}
	p, err := Program(name, vertex, sceneFS)
	if err != nil {
		return nil, err
	}
	if core33 && skinCrowdSupported {
		gl.ProgramUniform1i(p, gl.GetUniformLocation(p, gl.Str("skinInstances\x00")), 9)
		gl.ProgramUniform1i(p, gl.GetUniformLocation(p, gl.Str("skinPalettes\x00")), 10)
	}
	var palette uint32
	gl.CreateBuffers(1, &palette)
	gl.NamedBufferStorage(palette, MaxBones*64, nil, gl.DYNAMIC_STORAGE_BIT)
	addGPUBytes(MaxBones * 64)
	k := skinProgram(p, palette)
	if skinMultidrawSupported {
		vertex := strings.Replace(vertex, "#version 450 core\n", "#version 450 core\n#extension GL_ARB_shader_draw_parameters : require\n#define SKIN_INDIRECT\n", 1)
		if skinIndirectSupported {
			fragment := strings.Replace(sceneFS, "#version 450 core\n", "#version 450 core\n#extension GL_ARB_bindless_texture : require\n#define SKIN_INDIRECT\n", 1)
			indirect, err := Program("skinned bindless indirect", vertex, fragment)
			if err != nil {
				log.Printf("skinned bindless shader: %v", err)
			} else {
				k.indirect = skinProgram(indirect, palette)
			}
		}
		if k.indirect == nil {
			fragment := strings.Replace(sceneFS, "#version 450 core\n", "#version 450 core\n#define SKIN_INDIRECT\n#define SKIN_BOUND\n", 1)
			indirect, err := Program("skinned bound indirect", vertex, fragment)
			if err != nil {
				log.Printf("skinned bound shader: %v", err)
			} else {
				k.indirect = skinProgram(indirect, palette)
				k.indirect.boundCrowdTextures = true
				log.Printf("OpenGL crowd draw path: indirect with bound textures")
			}
		}
	}
	return k, nil
}

// CrowdInstancing reports whether this program can read batched poses.
func (k *Skinner) CrowdInstancing() bool { return k.uCrowdBase >= 0 }

func skinProgram(p, palette uint32) *Skinner {
	u := func(n string) int32 { return gl.GetUniformLocation(p, gl.Str(n+"\x00")) }
	return &Skinner{prog: p, uCrowdBase: u("crowdBase"), uCrowdDrawOffset: u("drawOffset"), palette: palette, uBoneCount: u("boneCount"), uWorld: u("world"), uViewProj: u("worldViewProj"), uView: u("worldView"),
		uLight: u("lightDir"), uAmb: u("ambient"), uMode: u("mode"), uRef: u("alphaRef"),
		uFogColor: u("fogColor"), uFogRange: u("fogRange"), uClipPlane: u("clipPlane"), uOpacity: u("actorOpacity"), uCorpseFade: u("corpseFade")}
}

// Begin binds the program with the scene's camera, light and fog.
func (k *Skinner) Begin(s *Scene3D, ambient float32) {
	// A creature can follow UI previews, shadows or transparent emitters.
	// Establish its own depth contract instead of inheriting the previous pass.
	gl.Enable(gl.DEPTH_TEST)
	s.applyDepthMode()
	gl.DepthMask(true)
	gl.Disable(gl.BLEND)
	gl.Disable(gl.CULL_FACE)
	gl.Disable(gl.POLYGON_OFFSET_FILL)
	gl.UseProgram(k.prog)
	k.SetOpacity(1)
	k.SetCorpseFade(0)
	gl.BindBufferBase(gl.UNIFORM_BUFFER, 0, k.palette)
	gl.Uniform4fv(k.uClipPlane, 1, &s.ClipPlane[0])
	k.view, k.projection = s.View, s.depthProjection(s.Proj)
	k.camera = s
	gl.Uniform3f(k.uLight, s.LightDir[0], s.LightDir[1], s.LightDir[2])
	gl.Uniform1f(k.uAmb, ambient)
	gl.Uniform3f(k.uFogColor, s.FogColor[0], s.FogColor[1], s.FogColor[2])
	gl.Uniform2f(k.uFogRange, s.FogStart, s.FogEnd)
	// Native skin uses material/actor opacity, not DDS alpha, after the
	// alpha-test decision. Low-alpha shoulder textures must still write an
	// opaque surface into offscreen world and portrait buffers.
	gl.Uniform1i(k.uMode, 10)
	if s.Shadow {
		gl.Uniform1i(k.uMode, 7)
	}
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
	gl.UniformMatrix4fv(k.uWorld, 1, false, &k.uniformWorld[0])
	gl.UniformMatrix4fv(k.uView, 1, false, &k.uniformView[0])
	gl.UniformMatrix4fv(k.uViewProj, 1, false, &k.uniformVP[0])
}

// SetPalette selects the inverse-bind palette for subsequent parts.
func (k *Skinner) SetPalette(bones []M4) {
	n := min(len(bones), MaxBones)
	gl.Uniform1i(k.uBoneCount, int32(n))
	if n > 0 {
		gl.NamedBufferSubData(k.palette, 0, n*64, unsafe.Pointer(&bones[0][0]))
	}
}

func (k *Skinner) Delete() {
	if k == nil || k.palette == 0 {
		return
	}
	gl.DeleteBuffers(1, &k.palette)
	if k.crowdTexture != 0 {
		gl.DeleteTextures(1, &k.crowdTexture)
	}
	k.crowdAtlas.delete()
	gl.DeleteProgram(k.prog)
	if k.indirect != nil {
		gl.DeleteProgram(k.indirect.prog)
		k.indirect = nil
	}
	if k.coreCrowd != nil {
		gl.DeleteProgram(k.coreCrowd.prog)
		k.coreCrowd = nil
	}
	for i, buffer := range k.crowdBuffers {
		if buffer != 0 {
			gl.DeleteBuffers(1, &k.crowdBuffers[i])
			removeGPUBytes(k.crowdBytes[i])
		}
	}
	removeGPUBytes(MaxBones * 64)
	k.palette, k.prog = 0, 0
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
	gl.Uniform1f(k.uRef, alphaRef)
	// Native skinned surfaces use clockwise front faces, including opaque NPCs.
	if twoSided {
		gl.Disable(gl.CULL_FACE)
	} else {
		gl.Enable(gl.CULL_FACE)
		gl.FrontFace(gl.CW)
		gl.CullFace(gl.BACK)
	}
	if k.opacity < 1 {
		gl.Enable(gl.BLEND)
		gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
		gl.DepthMask(true)
	} else {
		gl.Disable(gl.BLEND)
	}
	bindDiffuse(t)
	gl.BindVertexArray(m.vao)
	gl.DrawElements(gl.TRIANGLES, m.Count, m.indexType, nil)
	gl.DepthMask(true)
	gl.Disable(gl.CULL_FACE)
	gl.FrontFace(gl.CCW)
	gl.Disable(gl.BLEND)
	drawCalls++
}

// SetAmbient selects a part's native lighting. Cloak shoulders disable D3D
// lighting and therefore use their texture at full brightness.
func (k *Skinner) SetAmbient(ambient float32) {
	gl.Uniform1f(k.uAmb, ambient)
}

// SetOpacity applies a scoped ghost alpha; Begin restores opaque drawing.
func (k *Skinner) SetOpacity(alpha float32) {
	k.opacity = alpha
	gl.Uniform1f(k.uOpacity, alpha)
	if alpha < 1 {
		gl.Uniform1i(k.uMode, 10)
	}
}

// SetCorpseFade keeps depth writes and opaque drawing, with no blending pass.
func (k *Skinner) SetCorpseFade(fade float32) { gl.Uniform1f(k.uCorpseFade, min(1, max(0, fade))) }
