package render

import (
	"slices"
	"strings"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

const effectTextureCount = 8

// A matrix, tint and (keyframe, keyframe, blend, texture slot).
const effectRecordTexels = 6

const effectBatchVS = `#version 330 core
layout(location=0) in vec3 pos;
layout(location=2) in vec2 uv;
#ifdef EFFECT_ATLAS
uniform sampler2D placements;
vec4 fetchPlacement(int i) { return texelFetch(placements,ivec2(i&1023,i>>10),0); }
uniform sampler2D keyVertices;
vec4 fetchKey(int i) { return texelFetch(keyVertices,ivec2(i&1023,i>>10),0); }
#else
uniform samplerBuffer placements;
uniform samplerBuffer keyVertices;
vec4 fetchPlacement(int i) { return texelFetch(placements,i); }
vec4 fetchKey(int i) { return texelFetch(keyVertices,i); }
#endif
uniform mat4 view, projection;
uniform vec4 cameraEye;
uniform bool hasKeys;
uniform int firstInstance;
uniform vec3 flatPositions[6];
uniform vec4 flatUV[6];
uniform vec4 clipPlane;
out vec2 vUV;
flat out vec4 vTint;
flat out int vTexture;

mat4 placementMatrix(int i) {
	return mat4(fetchPlacement(i), fetchPlacement(i+1),
	            fetchPlacement(i+2), fetchPlacement(i+3));
}

void main() {
	int instance=firstInstance+gl_InstanceID;
	int i=instance*6;
	vec4 local=vec4(pos,1);
	vec4 pose=fetchPlacement(i+5);
	// Upper bits select one topology in the shared billboard mesh.
	int material=int(pose.w);
	int topology=material/8;
	int vertexTopology=gl_VertexID<4 ? 1 : (gl_VertexID<13 ? 2 : 3);
	if (topology!=0 && vertexTopology!=topology) {
		gl_Position=vec4(0,0,0,1);
		gl_ClipDistance[0]=1.0;
		vUV=vec2(0); vTint=vec4(0); vTexture=0;
		return;
	}
	vUV=uv;
	if (topology==3) {
		local=vec4(flatPositions[gl_VertexID-13],1.0);
		vUV=flatUV[gl_VertexID-13].xy;
	}
	if (hasKeys) {
		int a=(int(pose.x)+gl_VertexID)*2, b=(int(pose.y)+gl_VertexID)*2;
		vec3 pa=fetchKey(a).xyz, pb=fetchKey(b).xyz;
		vec2 ua=fetchKey(a+1).xy, ub=fetchKey(b+1).xy;
		local=vec4(pa+(pb-pa)*pose.z,1.0);
		vUV=ua+(ub-ua)*pose.z;
	}
	mat4 world=placementMatrix(i);
	vec4 absolute=world*local;
	vec4 eyeSpace;
	if (cameraEye.w==0.0) {
		eyeSpace=view*absolute;
	} else {
		vec3 delta=mat3(view)*(world[3].xyz-cameraEye.xyz);
		if (world[0].w==0.0 && world[1].w==0.0 && world[2].w==0.0 && world[3].w==1.0) {
			eyeSpace=vec4(mat3(view)*(mat3(world)*local.xyz)+delta,1.0);
		} else {
			mat4 modelView=view*world;
			modelView[3].xyz=delta;
			eyeSpace=modelView*local;
		}
	}
	gl_Position=projection*eyeSpace;
	if (any(notEqual(clipPlane,vec4(0.0)))) {
		gl_ClipDistance[0]=dot(absolute,clipPlane);
	}
	vTint=fetchPlacement(i+4);
	vTexture=material&7;
}
`

const effectBatchFS = `#version 330 core
uniform sampler2D images[8];
in vec2 vUV;
flat in vec4 vTint;
flat in int vTexture;
out vec4 frag;
void main() {
	vec2 dx=dFdx(vUV), dy=dFdy(vUV);
	vec4 color;
	switch (vTexture) {
	case 0: color=textureGrad(images[0],vUV,dx,dy); break;
	case 1: color=textureGrad(images[1],vUV,dx,dy); break;
	case 2: color=textureGrad(images[2],vUV,dx,dy); break;
	case 3: color=textureGrad(images[3],vUV,dx,dy); break;
	case 4: color=textureGrad(images[4],vUV,dx,dy); break;
	case 5: color=textureGrad(images[5],vUV,dx,dy); break;
	case 6: color=textureGrad(images[6],vUV,dx,dy); break;
	default: color=textureGrad(images[7],vUV,dx,dy); break;
	}
	frag=color*vTint;
}
`

type coreEffectDraw struct {
	flat         *effectFlatMesh
	mesh         *Mesh
	geometry     *EffectGeometry
	src, dst     uint32
	repeats      [effectTextureCount]bool
	first, end   int
	textures     [effectTextureCount]*Texture
	textureCount int
}

type effectBatch struct {
	program, placementTexture         uint32
	placementAtlas                    vertexTexels
	placements                        effectUpload
	clipPlane, firstInstance, hasKeys int32
	view, projection, eye             int32
	billboards                        *Mesh
	flatPosition, flatUV              int32
	active                            coreEffectDraw
	draws                             []coreEffectDraw
	repeated                          []*Texture
	instances                         [][effectRecordTexels * 4]float32
}

func newEffectBatch() (effectBatch, error) {
	vertex := effectBatchVS
	if coreVertexAtlas {
		vertex = strings.Replace(vertex, "#version 330 core\n", "#version 330 core\n#define EFFECT_ATLAS 1\n", 1)
	}
	program, err := Program("effect batches", vertex, effectBatchFS)
	if err != nil {
		return effectBatch{}, err
	}
	var previous int32
	gl.GetIntegerv(gl.CURRENT_PROGRAM, &previous)
	gl.UseProgram(program)
	samplers := [...]int32{0, 1, 2, 3, 4, 5, 6, 7}
	gl.Uniform1iv(gl.GetUniformLocation(program, gl.Str("images[0]\x00")), int32(len(samplers)), &samplers[0])
	gl.Uniform1i(gl.GetUniformLocation(program, gl.Str("placements\x00")), 8)
	gl.Uniform1i(gl.GetUniformLocation(program, gl.Str("keyVertices\x00")), 9)
	gl.UseProgram(uint32(previous))
	return effectBatch{
		program:       program,
		flatPosition:  gl.GetUniformLocation(program, gl.Str("flatPositions[0]\x00")),
		flatUV:        gl.GetUniformLocation(program, gl.Str("flatUV[0]\x00")),
		view:          gl.GetUniformLocation(program, gl.Str("view\x00")),
		projection:    gl.GetUniformLocation(program, gl.Str("projection\x00")),
		eye:           gl.GetUniformLocation(program, gl.Str("cameraEye\x00")),
		clipPlane:     gl.GetUniformLocation(program, gl.Str("clipPlane\x00")),
		firstInstance: gl.GetUniformLocation(program, gl.Str("firstInstance\x00")),
		hasKeys:       gl.GetUniformLocation(program, gl.Str("hasKeys\x00")),
	}, nil
}

// slot keeps adjacent draws together until their geometry, material state or
// available texture units change.
func (b *effectBatch) slot(mesh *Mesh, texture *Texture, geometry *EffectGeometry, src, dst uint32, repeat bool, flat *effectFlatMesh) int {
	draw := &b.active
	state := coreEffectDraw{mesh: mesh, geometry: geometry, src: src, dst: dst, flat: flat, first: len(b.instances)}
	if draw.mesh != mesh || draw.geometry != geometry || draw.src != src || draw.dst != dst || flat != nil && draw.flat != nil && draw.flat != flat {
		b.seal()
		*draw = state
	}
	slot := 0
	for slot < draw.textureCount && draw.textures[slot] != texture {
		slot++
	}
	if slot == effectTextureCount || slot < draw.textureCount && draw.repeats[slot] != repeat {
		b.seal()
		*draw = state
		slot = 0
	}
	if slot == draw.textureCount {
		draw.textures[slot] = texture
		draw.repeats[slot] = repeat
		draw.textureCount++
	}
	if flat != nil {
		draw.flat = flat
	}
	return slot
}

func (b *effectBatch) seal() {
	if b.active.mesh != nil && b.active.first < len(b.instances) {
		b.active.end = len(b.instances)
		b.draws = append(b.draws, b.active)
	}
	b.active = coreEffectDraw{}
}

func (s *Scene3D) flushCoreEffects() {
	b := &s.coreEffects
	if len(b.instances) == 0 {
		return
	}
	b.seal()
	if s.effectPass.texture != nil && s.effectPass.repeat {
		s.effectPass.texture.SetWrap(false)
	}
	s.effectPass.texture = nil
	gl.UseProgram(b.program)
	gl.Uniform4fv(b.clipPlane, 1, &s.ClipPlane[0])
	data := unsafe.Pointer(&b.instances[0])
	if coreVertexAtlas {
		gl.ActiveTexture(gl.TEXTURE0 + 8)
		b.placementAtlas.upload(false, len(b.instances)*effectRecordTexels, data)
	} else {
		b.placements.upload(len(b.instances)*int(unsafe.Sizeof(b.instances[0])), data)
		bindBufferTexture(8, gl.RGBA32F, b.placements.id, &b.placementTexture)
	}
	gl.UniformMatrix4fv(b.view, 1, false, &s.View[0])
	gl.UniformMatrix4fv(b.projection, 1, false, &s.projection[0])
	relative := float32(0)
	if s.cameraValid && s.View == s.cameraView {
		relative = 1
	}
	gl.Uniform4f(b.eye, s.cameraEye[0], s.cameraEye[1], s.cameraEye[2], relative)
	var bound [effectTextureCount]*Texture
	var boundGeometry *EffectGeometry
	var boundFlat *effectFlatMesh
	gl.Uniform1i(b.hasKeys, 0)
	for _, draw := range b.draws {
		for i, texture := range draw.textures[:draw.textureCount] {
			if bound[i] != texture {
				gl.BindTextureUnit(uint32(i), texture.ID)
				bound[i] = texture
			}
			if draw.repeats[i] {
				b.repeated = append(b.repeated, texture)
			}
			texture.SetWrap(draw.repeats[i])
		}
		if draw.geometry != boundGeometry {
			hasKeys := int32(0)
			if draw.geometry != nil {
				g := draw.geometry
				if coreVertexAtlas {
					gl.BindTextureUnit(9, g.coreKeys.id)
				} else {
					bindBufferTexture(9, gl.RGBA32F, g.keys, &g.coreTexture)
				}
				hasKeys = 1
			}
			gl.Uniform1i(b.hasKeys, hasKeys)
			boundGeometry = draw.geometry
		}
		if draw.flat != nil && boundFlat != draw.flat {
			gl.Uniform3fv(b.flatPosition, 6, &draw.flat.positions[0][0])
			gl.Uniform4fv(b.flatUV, 6, &draw.flat.uv[0][0])
			boundFlat = draw.flat
		}
		s.effectBlend(draw.src, draw.dst)
		gl.DrawIndexedPlacement(b.firstInstance, int32(draw.first), draw.mesh.vao, draw.mesh.indexType,
			draw.mesh.Count, int32(draw.end-draw.first))
		drawCalls++
	}
	for _, texture := range b.repeated {
		texture.SetWrap(false)
	}
	clear(b.repeated)
	b.repeated = b.repeated[:0]
	gl.UseProgram(s.prog)
	s.worldUniformsValid = false
	clear(b.draws)
	b.draws, b.instances = b.draws[:0], b.instances[:0]
}

func (s *Scene3D) queueCoreEffect(m *Mesh, t *Texture, worlds []M4, colors [][4]float32, poses []EffectPose, geometry *EffectGeometry, src, dst uint32, repeat bool) {
	s.queueCoreEffectMode(m, t, worlds, colors, poses, geometry, src, dst, repeat, 0, nil)
}

func (s *Scene3D) queueCoreEffectMode(m *Mesh, t *Texture, worlds []M4, colors [][4]float32, poses []EffectPose, geometry *EffectGeometry, src, dst uint32, repeat bool, mode int, flat *effectFlatMesh) {
	b := &s.coreEffects
	limit := 16384
	if !coreVertexAtlas {
		limit = min(limit, coreTextureBufferTexels/effectRecordTexels)
	}
	for start := 0; start < len(worlds); {
		if len(b.instances) == limit {
			s.flushCoreEffects()
		}
		n := min(limit-len(b.instances), len(worlds)-start)
		slot := b.slot(m, t, geometry, src, dst, repeat, flat)
		old := len(b.instances)
		b.instances = slices.Grow(b.instances, n)[:old+n]
		for i, world := range worlds[start : start+n] {
			record := &b.instances[old+i]
			copy(record[:16], world[:])
			copy(record[16:20], colors[start+i][:])
			if len(poses) != 0 {
				copy(record[20:23], poses[start+i][:3])
			}
			record[23] = float32(slot + mode)
		}
		start += n
	}
}

func (s *Scene3D) drawCoreEffectsDirect(m *Mesh, t *Texture, worlds []M4, colors [][4]float32, poses []EffectPose, geometry *EffectGeometry, src, dst uint32, repeat bool) {
	s.effectMaterial(t, src, dst, repeat)
	previous := s.effectPass
	s.effectPass = effectPassState{src: src, dst: dst}
	s.queueCoreEffect(m, t, worlds, colors, poses, geometry, src, dst, repeat)
	s.flushCoreEffects()
	s.effectPass = previous
}

// QueueEffectBillboard uses the combined triangle list during a 3.3 effect pass.
func (s *Scene3D) QueueEffectBillboard(t *Texture, worlds []M4, colors [][4]float32, source, destination int32, mirror bool) bool {
	if !core33 || !s.effectPass.active {
		return false
	}
	src, dst, ok := EFTBlend(source, destination)
	if !ok || t == nil || len(worlds) == 0 || len(worlds) != len(colors) {
		return true
	}

	mode := effectTextureCount
	if mirror {
		mode = 2 * effectTextureCount
	}
	s.queueCoreEffectMode(s.coreEffects.billboardMesh(), t, worlds, colors, nil, nil, src, dst, !mirror, mode, nil)
	return true
}

func (b *effectBatch) billboardMesh() *Mesh {
	if b.billboards == nil {
		vertices, indices := EffectBillboardGeometry(false)
		mirrored, mirroredIndices := EffectBillboardGeometry(true)
		for _, index := range mirroredIndices {
			indices = append(indices, uint32(len(vertices))+index)
		}
		vertices = append(vertices, mirrored...)
		// A static 3DE quad fills these vertices through shader uniforms.
		for range 6 {
			indices = append(indices, uint32(len(vertices)))
			vertices = append(vertices, Vertex{})
		}
		b.billboards = NewMesh(vertices, indices)
	}
	return b.billboards
}

func (b *effectBatch) delete() {
	if b.program == 0 {
		return
	}
	if b.billboards != nil {
		b.billboards.Delete()
	}
	gl.DeleteProgram(b.program)
	if b.placementTexture != 0 {
		gl.DeleteTextures(1, &b.placementTexture)
	}
	b.placementAtlas.delete()
	b.placements.delete()
	*b = effectBatch{}
}
