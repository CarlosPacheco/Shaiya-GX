package render

import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

const effectTextureCount = 8

const effectBatchVS = `#version 330 core
layout(location=0) in vec3 pos;
layout(location=2) in vec2 uv;
uniform samplerBuffer placements;
uniform samplerBuffer keyVertices;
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
	int i=(firstInstance+gl_InstanceID)*11;
	vec4 local=vec4(pos,1);
	vec4 material=texelFetch(placements,i+9);
	vUV=uv;
	if (hasKeys) {
		vec3 pose=texelFetch(placements,i+10).xyz;
		int a=(int(pose.x)+gl_VertexID)*2, b=(int(pose.y)+gl_VertexID)*2;
		vec3 pa=texelFetch(keyVertices,a).xyz, pb=texelFetch(keyVertices,b).xyz;
		vec2 ua=texelFetch(keyVertices,a+1).xy, ub=texelFetch(keyVertices,b+1).xy;
		local=vec4(pa+(pb-pa)*pose.z,1.0);
		vUV=ua+(ub-ua)*pose.z;
	}
	gl_Position=placementMatrix(i)*local;
	gl_ClipDistance[0]=dot(placementMatrix(i+4)*local,clipPlane);
	vTint=texelFetch(placements,i+8);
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
	program, buffer, placements       uint32
	clipPlane, firstInstance, hasKeys int32
	bytes                             uint64
	active                            coreEffectDraw
	draws                             []coreEffectDraw
	repeated                          []*Texture
	instances                         [][44]float32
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
	gl.UseProgram(uint32(previous))
	return effectBatch{
		program:       program,
		clipPlane:     gl.GetUniformLocation(program, gl.Str("clipPlane\x00")),
		firstInstance: gl.GetUniformLocation(program, gl.Str("firstInstance\x00")),
		hasKeys:       gl.GetUniformLocation(program, gl.Str("hasKeys\x00")),
	}, nil
}

// appendEffect preserves submission order by flushing at every geometry,
// sampler, blend or capacity boundary.
func (s *Scene3D) appendEffect(mesh *Mesh, texture *Texture, world M4, color [4]float32, pose EffectPose, geometry *EffectGeometry, src, dst uint32, repeat bool) {
	const maxInstances = 4096 // Eleven texels per instance, within the GL 3.3 minimum.
	b := &s.coreEffects
	if len(b.instances) == maxInstances {
		s.flushCoreEffects()
	}
	draw := &b.active
	if draw.mesh != mesh || draw.geometry != geometry || draw.src != src || draw.dst != dst || draw.repeat != repeat {
		b.seal()
		*draw = coreEffectDraw{mesh: mesh, geometry: geometry, src: src, dst: dst, repeat: repeat, first: len(b.instances)}
	}
	slot := 0
	for slot < draw.textureCount && draw.textures[slot] != texture {
		slot++
	}
	if slot == effectTextureCount {
		b.seal()
		*draw = coreEffectDraw{mesh: mesh, geometry: geometry, src: src, dst: dst, repeat: repeat, first: len(b.instances)}
		slot = 0
	}
	if slot == draw.textureCount {
		draw.textures[slot] = texture
		draw.textureCount++
	}
	mvp := s.modelView(world).Mul(s.projection)
	var instance [44]float32
	copy(instance[:16], mvp[:])
	copy(instance[16:32], world[:])
	copy(instance[32:36], color[:])
	instance[36] = float32(slot)
	copy(instance[40:], pose[:])
	b.instances = append(b.instances, instance)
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
	if b.buffer == 0 {
		gl.GenBuffers(1, &b.buffer)
	}
	size := int(unsafe.Sizeof(b.instances[0])) * len(b.instances)
	gl.NamedBufferData(b.buffer, size, unsafe.Pointer(&b.instances[0]), gl.STREAM_DRAW)
	removeGPUBytes(b.bytes)
	b.bytes = uint64(size)
	addGPUBytes(b.bytes)
	bindBufferTexture(8, gl.RGBA32F, b.buffer, &b.placements)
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
	b.draws, b.instances = b.draws[:0], b.instances[:0]
}

func (s *Scene3D) queueCoreEffect(m *Mesh, t *Texture, worlds []M4, colors [][4]float32, poses []EffectPose, geometry *EffectGeometry, src, dst uint32, repeat bool) {
	for i, world := range worlds {
		var pose EffectPose
		if len(poses) != 0 {
			pose = poses[i]
		}
		s.appendEffect(m, t, world, colors[i], pose, geometry, src, dst, repeat)
	}
}

func (b *effectBatch) delete() {
	if b.program == 0 {
		return
	}
	gl.DeleteProgram(b.program)
	gl.DeleteTextures(1, &b.placements)
	gl.DeleteBuffers(1, &b.buffer)
	removeGPUBytes(b.bytes)
	*b = effectBatch{}
}
