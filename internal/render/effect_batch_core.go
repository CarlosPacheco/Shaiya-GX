package render

import (
	"slices"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

const effectTextureCount = 8

const effectBatchVS = `#version 330 core
layout(location=0) in vec3 pos;
layout(location=2) in vec2 uv;
uniform samplerBuffer placements;
uniform samplerBuffer keyVertices;
uniform samplerBuffer clipWorlds;
uniform bool hasKeys;
uniform int firstInstance;
uniform vec4 clipPlane;
out vec2 vUV;
flat out vec4 vTint;
flat out int vTexture;

mat4 placementMatrix(int i) {
	return mat4(texelFetch(placements,i), texelFetch(placements,i+1),
	            texelFetch(placements,i+2), texelFetch(placements,i+3));
}

void main() {
	int instance=firstInstance+gl_InstanceID;
	int i=instance*7;
	vec4 local=vec4(pos,1);
	vec4 material=texelFetch(placements,i+5);
	vUV=uv;
	if (hasKeys) {
		vec3 pose=texelFetch(placements,i+6).xyz;
		int a=(int(pose.x)+gl_VertexID)*2, b=(int(pose.y)+gl_VertexID)*2;
		vec3 pa=texelFetch(keyVertices,a).xyz, pb=texelFetch(keyVertices,b).xyz;
		vec2 ua=texelFetch(keyVertices,a+1).xy, ub=texelFetch(keyVertices,b+1).xy;
		local=vec4(pa+(pb-pa)*pose.z,1.0);
		vUV=ua+(ub-ua)*pose.z;
	}
	gl_Position=placementMatrix(i)*local;
	if (any(notEqual(clipPlane,vec4(0.0)))) {
		int at=instance*4;
		mat4 world=mat4(texelFetch(clipWorlds,at), texelFetch(clipWorlds,at+1),
		               texelFetch(clipWorlds,at+2), texelFetch(clipWorlds,at+3));
		gl_ClipDistance[0]=dot(world*local,clipPlane);
	}
	vTint=texelFetch(placements,i+4);
	vTexture=int(material.x);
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
	mesh         *Mesh
	geometry     *EffectGeometry
	src, dst     uint32
	repeat       bool
	first, end   int
	textures     [effectTextureCount]*Texture
	textureCount int
}

type effectBatch struct {
	program, placementTexture, clipTexture uint32
	placements, clipWorlds                 effectUpload
	clipPlane, firstInstance, hasKeys      int32
	active                                 coreEffectDraw
	draws                                  []coreEffectDraw
	repeated                               []*Texture
	instances                              [][28]float32
	clipMatrices                           []M4
}

func newEffectBatch() (effectBatch, error) {
	program, err := Program("effect batches", effectBatchVS, effectBatchFS)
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
	gl.Uniform1i(gl.GetUniformLocation(program, gl.Str("clipWorlds\x00")), 10)
	gl.UseProgram(uint32(previous))
	return effectBatch{
		program:       program,
		clipPlane:     gl.GetUniformLocation(program, gl.Str("clipPlane\x00")),
		firstInstance: gl.GetUniformLocation(program, gl.Str("firstInstance\x00")),
		hasKeys:       gl.GetUniformLocation(program, gl.Str("hasKeys\x00")),
	}, nil
}

// slot keeps adjacent draws together until their geometry, material state or
// available texture units change.
func (b *effectBatch) slot(mesh *Mesh, texture *Texture, geometry *EffectGeometry, src, dst uint32, repeat bool) int {
	draw := &b.active
	state := coreEffectDraw{mesh: mesh, geometry: geometry, src: src, dst: dst, repeat: repeat, first: len(b.instances)}
	if draw.mesh != mesh || draw.geometry != geometry || draw.src != src || draw.dst != dst || draw.repeat != repeat {
		b.seal()
		*draw = state
	}
	slot := 0
	for slot < draw.textureCount && draw.textures[slot] != texture {
		slot++
	}
	if slot == effectTextureCount {
		b.seal()
		*draw = state
		slot = 0
	}
	if slot == draw.textureCount {
		draw.textures[slot] = texture
		draw.textureCount++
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
	b.placements.upload(len(b.instances)*int(unsafe.Sizeof(b.instances[0])), unsafe.Pointer(&b.instances[0]))
	bindBufferTexture(8, gl.RGBA32F, b.placements.id, &b.placementTexture)
	if len(b.clipMatrices) != 0 {
		b.clipWorlds.upload(len(b.clipMatrices)*64, unsafe.Pointer(&b.clipMatrices[0]))
		bindBufferTexture(10, gl.RGBA32F, b.clipWorlds.id, &b.clipTexture)
	}
	var bound [effectTextureCount]*Texture
	var boundGeometry *EffectGeometry
	gl.Uniform1i(b.hasKeys, 0)
	for _, draw := range b.draws {
		for i, texture := range draw.textures[:draw.textureCount] {
			if bound[i] != texture {
				gl.BindTextureUnit(uint32(i), texture.ID)
				bound[i] = texture
			}
			if draw.repeat {
				b.repeated = append(b.repeated, texture)
			}
			texture.SetWrap(draw.repeat)
		}
		if draw.geometry != boundGeometry {
			hasKeys := int32(0)
			if draw.geometry != nil {
				g := draw.geometry
				bindBufferTexture(9, gl.RGBA32F, g.keys, &g.coreTexture)
				hasKeys = 1
			}
			gl.Uniform1i(b.hasKeys, hasKeys)
			boundGeometry = draw.geometry
		}
		s.effectBlend(draw.src, draw.dst)
		gl.Uniform1i(b.firstInstance, int32(draw.first))
		gl.BindVertexArray(draw.mesh.vao)
		gl.DrawElementsInstanced(gl.TRIANGLES, draw.mesh.Count, draw.mesh.indexType, nil, int32(draw.end-draw.first))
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
	b.draws, b.instances, b.clipMatrices = b.draws[:0], b.instances[:0], b.clipMatrices[:0]
}

func (s *Scene3D) queueCoreEffect(m *Mesh, t *Texture, worlds []M4, colors [][4]float32, poses []EffectPose, geometry *EffectGeometry, src, dst uint32, repeat bool) {
	b := &s.coreEffects
	limit := min(16384, coreTextureBufferTexels/7)
	relative := s.cameraValid && s.View == s.cameraView
	perspective := sparseEffectPerspective(s.projection)
	for start := 0; start < len(worlds); {
		if len(b.instances) == limit {
			s.flushCoreEffects()
		}
		n := min(limit-len(b.instances), len(worlds)-start)
		slot := b.slot(m, t, geometry, src, dst, repeat)
		old := len(b.instances)
		b.instances = slices.Grow(b.instances, n)[:old+n]
		for i, world := range worlds[start : start+n] {
			mvp := s.effectMVP(world, relative, perspective)
			record := &b.instances[old+i]
			copy(record[:16], mvp[:])
			copy(record[16:20], colors[start+i][:])
			record[20] = float32(slot)
			if len(poses) != 0 {
				copy(record[24:], poses[start+i][:])
			}
		}
		if s.ClipPlane != [4]float32{} {
			b.clipMatrices = append(b.clipMatrices, worlds[start:start+n]...)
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

func (b *effectBatch) delete() {
	if b.program == 0 {
		return
	}
	gl.DeleteProgram(b.program)
	gl.DeleteTextures(1, &b.placementTexture)
	gl.DeleteTextures(1, &b.clipTexture)
	b.placements.delete()
	b.clipWorlds.delete()
	*b = effectBatch{}
}
