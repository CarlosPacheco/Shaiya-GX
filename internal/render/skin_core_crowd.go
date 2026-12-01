package render

import (
	"cmp"
	"log"
	"math"
	"slices"
	"strings"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

const coreSkinTextureCount = 16
const coreSkinGroupUnit = 11

const coreSkinFS = `#version 330 core
uniform sampler2D skinTextures[16];
uniform vec3 fogColor;
uniform vec2 fogRange;
in vec2 vUV;
in float vDiffuse, vDepth;
in vec4 vEffectColor;
flat in int vSkinSlot;
flat in float vSkinAlphaRef;
out vec4 frag;
vec4 skinSample(vec2 uv, vec2 dx, vec2 dy) {
	switch (vSkinSlot) {
		case 0: return textureGrad(skinTextures[0], uv, dx, dy);
		case 1: return textureGrad(skinTextures[1], uv, dx, dy);
		case 2: return textureGrad(skinTextures[2], uv, dx, dy);
		case 3: return textureGrad(skinTextures[3], uv, dx, dy);
		case 4: return textureGrad(skinTextures[4], uv, dx, dy);
		case 5: return textureGrad(skinTextures[5], uv, dx, dy);
		case 6: return textureGrad(skinTextures[6], uv, dx, dy);
		case 7: return textureGrad(skinTextures[7], uv, dx, dy);
		case 8: return textureGrad(skinTextures[8], uv, dx, dy);
		case 9: return textureGrad(skinTextures[9], uv, dx, dy);
		case 10: return textureGrad(skinTextures[10], uv, dx, dy);
		case 11: return textureGrad(skinTextures[11], uv, dx, dy);
		case 12: return textureGrad(skinTextures[12], uv, dx, dy);
		case 13: return textureGrad(skinTextures[13], uv, dx, dy);
		case 14: return textureGrad(skinTextures[14], uv, dx, dy);
		default: return textureGrad(skinTextures[15], uv, dx, dy);
	}
}
void main() {
	vec2 dx = dFdx(vUV), dy = dFdy(vUV);
	if (vEffectColor.r > 0.0) {
		const int bayer[16] = int[16](0,8,2,10,12,4,14,6,3,11,1,9,15,7,13,5);
		ivec2 pixel = ivec2(gl_FragCoord.xy)&3;
		float threshold = (float(bayer[pixel.y*4+pixel.x])+.5)/16.0;
		if (1.0-vEffectColor.r <= threshold) discard;
	}
	vec4 c = skinSample(vUV, dx, dy);
	if (c.a <= vSkinAlphaRef) discard;
	c.rgb *= vDiffuse;
	if (fogRange.y > fogRange.x) {
		float f = clamp((fogRange.y-vDepth)/(fogRange.y-fogRange.x), 0.0, 1.0);
		c.rgb = mix(fogColor, c.rgb, f);
	}
	frag = vec4(c.rgb, vEffectColor.a);
}`

func (k *Skinner) prepareCoreCrowd() bool {
	if k.coreCrowdTried {
		return k.coreCrowd != nil
	}
	k.coreCrowdTried = true
	const header = "#version 330 core\n"
	defines := "#define SKIN_CROWD\n#define CORE_SKIN_BATCH\n"
	if coreVertexAtlas {
		defines += "#define SKIN_VERTEX_ATLAS\n"
	}
	vertex := strings.Replace(skinVS, header, header+defines, 1)
	p, err := Program("skinned packed instancing", vertex, coreSkinFS)
	if err != nil {
		log.Printf("OpenGL 3.3 packed skinned instancing unavailable: %v", err)
		return false
	}
	u := func(n string) int32 { return gl.GetUniformLocation(p, gl.Str(n+"\x00")) }
	gl.ProgramUniform1i(p, u("skinInstances"), 9)
	gl.ProgramUniform1i(p, u("skinPalettes"), 10)
	gl.ProgramUniform1i(p, u("skinGroups"), coreSkinGroupUnit)
	var previous int32
	gl.GetIntegerv(gl.CURRENT_PROGRAM, &previous)
	gl.UseProgram(p)
	var units [coreSkinTextureCount]int32
	for i := range units {
		units[i] = drawTextureUnit + int32(i)
	}
	gl.Uniform1iv(u("skinTextures[0]"), int32(len(units)), &units[0])
	gl.UseProgram(uint32(previous))
	k.coreCrowd = skinProgram(p, k.palette)
	return true
}

type coreSkinLocation struct {
	group   uint32
	indices []uint32
}

type coreSkinRun struct {
	first, count int
	instances    int
	twoSided     bool
	textures     drawTextures
}

// SkinCrowd retains packed geometry for one scene. Its meshes are immutable
// and must outlive the cache.
type SkinCrowd struct {
	vao, groupTexture               uint32
	boundVertexCapacity             int
	vertices                        packedMeshBuffer
	vertexIDs, indexData, groupData streamBuffer
	groupAtlas                      vertexTexels
	locations                       map[SkinGroup]coreSkinLocation
	geometry                        [][]uint32
	seen                            []bool
	planGroups, uploadedGroups      []uint32
	ids                             []uint32
	indices                         []uint32
	groups                          [][4]int32
	order                           []int
	runs                            []coreSkinRun
}

func (b *SkinCrowd) location(group SkinGroup) (coreSkinLocation, bool) {
	group.First, group.Count = 0, 0
	if at, ok := b.locations[group]; ok {
		return at, true
	}
	const maxVertices = 32 << 20
	mesh := group.Mesh
	size := mesh.vertexCount * skinVertexStride
	first := b.vertices.used / skinVertexStride
	limit := coreTextureBufferTexels
	if coreVertexAtlas {
		limit = vertexTextureWidth * vertexTextureWidth
	}
	if size == 0 || len(mesh.coreIndices) == 0 || b.vertices.used+size > maxVertices || len(b.locations) >= limit {
		return coreSkinLocation{}, false
	}
	b.vertices.copy(mesh.vbo, b.vertices.used, size, maxVertices)
	at := coreSkinLocation{group: uint32(len(b.locations)), indices: make([]uint32, len(mesh.coreIndices))}
	for i, index := range mesh.coreIndices {
		at.indices[i] = uint32(first) + index
	}
	b.locations[group] = at
	b.geometry = append(b.geometry, at.indices)
	b.seen = append(b.seen, false)
	b.ids = slices.Grow(b.ids, mesh.vertexCount)[:first+mesh.vertexCount]
	for i := first; i < len(b.ids); i++ {
		b.ids[i] = at.group
	}
	b.groups = append(b.groups, [4]int32{})
	return at, true
}

// Every group in a run has the same instance count. Packing those meshes lets
// the vertex shader select each original group's palettes with gl_InstanceID
// while submitting one indexed instanced draw for the whole run.
func (b *SkinCrowd) plan(groups []SkinGroup, ambient float32) bool {
	if b.locations == nil {
		b.locations = make(map[SkinGroup]coreSkinLocation)
	}
	b.order = b.order[:0]
	for i := range groups {
		b.order = append(b.order, i)
	}
	slices.SortStableFunc(b.order, func(i, j int) int {
		a, c := groups[i], groups[j]
		if a.TwoSided != c.TwoSided {
			if a.TwoSided {
				return 1
			}
			return -1
		}
		if byCount := cmp.Compare(a.Count, c.Count); byCount != 0 {
			return byCount
		}
		return cmp.Compare(diffuseTexture(a.Texture).ID, diffuseTexture(c.Texture).ID)
	})
	b.planGroups, b.runs = b.planGroups[:0], b.runs[:0]
	indexCount := 0
	clear(b.seen)
	for _, index := range b.order {
		group := groups[index]
		at, ok := b.location(group)
		if !ok || b.seen[at.group] || indexCount+len(at.indices) > 4<<20 {
			return false
		}
		b.seen[at.group] = true
		texture := diffuseTexture(group.Texture).ID
		var slot int
		if count := len(b.runs); count != 0 {
			run := &b.runs[count-1]
			if run.instances == group.Count && run.twoSided == group.TwoSided {
				slot, ok = run.textures.slot(texture, coreSkinTextureCount)
			} else {
				ok = false
			}
		} else {
			ok = false
		}
		if !ok {
			run := coreSkinRun{first: indexCount, instances: group.Count, twoSided: group.TwoSided}
			if len(b.runs) < cap(b.runs) {
				run.textures = b.runs[:cap(b.runs)][len(b.runs)].textures[:0]
			}
			slot, _ = run.textures.slot(texture, coreSkinTextureCount)
			b.runs = append(b.runs, run)
		}
		b.planGroups = append(b.planGroups, at.group)
		indexCount += len(at.indices)
		b.runs[len(b.runs)-1].count += len(at.indices)
		light := ambient
		if group.Unlit {
			light = 1
		}
		b.groups[at.group] = [4]int32{int32(group.First), int32(slot), int32(math.Float32bits(group.AlphaRef)), int32(math.Float32bits(light))}
	}
	return len(b.runs) < len(groups)
}

func (b *SkinCrowd) draw(k *Skinner, s *Scene3D, groups []SkinGroup, instances []SkinInstance, palettes *CrowdPalettes, ambient float32) (bool, int) {
	if s.Shadow || len(instances) == 0 || len(groups) < 2 || !b.plan(groups, ambient) || !k.prepareCoreCrowd() {
		return false, 0
	}
	if b.vao == 0 {
		gl.CreateVertexArrays(1, &b.vao)
	}
	if !slices.Equal(b.planGroups, b.uploadedGroups) {
		b.indices = b.indices[:0]
		for _, group := range b.planGroups {
			b.indices = append(b.indices, b.geometry[group]...)
		}
		b.indexData.upload(len(b.indices)*4, unsafe.Pointer(&b.indices[0]))
		b.uploadedGroups = append(b.uploadedGroups[:0], b.planGroups...)
	}
	if b.vertexIDs.bytes != uint64(len(b.ids)*4) {
		b.vertexIDs.upload(len(b.ids)*4, unsafe.Pointer(&b.ids[0]))
	}
	if b.boundVertexCapacity != b.vertices.capacity {
		bindSkinMeshLayout(b.vao, b.vertices.id, b.indexData.id)
		gl.VertexArrayVertexBuffer(b.vao, 1, b.vertexIDs.id, 0, 4)
		gl.VertexArrayAttribIFormat(b.vao, 5, 1, gl.UNSIGNED_INT, 0)
		gl.VertexArrayAttribBinding(b.vao, 5, 1)
		gl.EnableVertexArrayAttrib(b.vao, 5)
		b.boundVertexCapacity = b.vertices.capacity
	}
	k.coreCrowd.Begin(s, ambient)
	k.uploadCrowdInstances(instances)
	written := palettes.bind()
	if coreVertexAtlas {
		gl.ActiveTexture(gl.TEXTURE0 + coreSkinGroupUnit)
		b.groupAtlas.upload(true, len(b.groups), unsafe.Pointer(&b.groups[0]))
	} else {
		b.groupData.upload(len(b.groups)*vertexTexelSize, unsafe.Pointer(&b.groups[0]))
		bindBufferTexture(coreSkinGroupUnit, gl.RGBA32I, b.groupData.id, &b.groupTexture)
	}
	gl.BindVertexArray(b.vao)
	gl.FrontFace(gl.CW)
	gl.CullFace(gl.BACK)
	for _, run := range b.runs {
		if run.twoSided {
			gl.Disable(gl.CULL_FACE)
		} else {
			gl.Enable(gl.CULL_FACE)
		}
		run.textures.bind()
		gl.DrawElementsInstancedWithOffset(gl.TRIANGLES, int32(run.count), gl.UNSIGNED_INT, uintptr(run.first*4), int32(run.instances))
		drawCalls++
	}
	gl.Disable(gl.CULL_FACE)
	gl.FrontFace(gl.CCW)
	return true, written
}

func (b *SkinCrowd) Delete() {
	if b.vao != 0 {
		gl.DeleteVertexArrays(1, &b.vao)
	}
	if b.groupTexture != 0 {
		gl.DeleteTextures(1, &b.groupTexture)
	}
	b.vertices.delete()
	b.vertexIDs.delete()
	b.indexData.delete()
	b.groupData.delete()
	b.groupAtlas.delete()
}
