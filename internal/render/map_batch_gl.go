package render

import (
	"cmp"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"unsafe"
)

const defaultMapMaxVertices = 128 << 20

const defaultMapMaxIndices  = 64 << 20

type mapDrawRun struct {
	first    int
	count    int
	serial   int
	index    uint32
	cull     bool
	textures drawTextures
}

type mapPipeline struct {
	draw, bound, compute uint32
	initialized          bool
	materialAttribute    bool
}

func (b *MapBatch) vertexLimit() int {
	return cmp.Or(b.maxVertices, defaultMapMaxVertices)
}

func (b *MapBatch) indexLimit() int {
	return cmp.Or(b.maxIndices, defaultMapMaxIndices)
}

func (b *MapBatch) location(m *Mesh) (skinLocation, bool) {
	if loc, ok := b.meshes[m]; ok {
		return loc, m.vbo != 0
	}
	maxVertices, maxIndices := b.vertexLimit(), b.indexLimit()
	indexBytes := int(m.Count) * int(m.indexBytes)
	vertexBytes := int(m.bytes) - indexBytes
	at := (b.indices.used + 3) &^ 3
	if !m.immutable || m.vbo == 0 || indexBytes <= 0 || vertexBytes <= 0 ||
		b.vertices.used+vertexBytes > maxVertices || at+indexBytes > maxIndices {
		return skinLocation{}, false
	}
	if b.meshes == nil {
		b.meshes = make(map[*Mesh]skinLocation)
	}
	loc := skinLocation{b.vertices.used / vertexSize, at}
	b.vertices.copy(m.vbo, b.vertices.used, vertexBytes, maxVertices)
	b.indices.copy(m.ebo, at, indexBytes, maxIndices)
	b.meshes[m] = loc
	return loc, true
}

func (b *MapBatch) newRun(index uint32, cull bool) {
	if len(b.runs) < cap(b.runs) {
		b.runs = b.runs[:len(b.runs)+1]
		run := &b.runs[len(b.runs)-1]
		run.first, run.count, run.serial, run.index, run.cull = len(b.drawCommands), 0, -1, index, cull
		run.textures = run.textures[:0]
		return
	}
	b.runs = append(b.runs, mapDrawRun{first: len(b.drawCommands), serial: -1, index: index, cull: cull})
}

func (b *MapBatch) newSerialRun(drawIndex int) {
	if len(b.runs) < cap(b.runs) {
		b.runs = b.runs[:len(b.runs)+1]
		run := &b.runs[len(b.runs)-1]
		run.first, run.count, run.serial, run.index, run.cull = 0, 0, drawIndex, 0, false
		run.textures = run.textures[:0]
		return
	}
	b.runs = append(b.runs, mapDrawRun{serial: drawIndex})
}

func (b *MapBatch) drawIndirect(s *Scene3D, p *mapPipeline, translucent bool) {
	if b.vao == 0 {
		gl.CreateVertexArrays(1, &b.vao)
	}
	if b.boundVertexCapacity != b.vertices.capacity || b.boundIndexCapacity != b.indices.capacity {
		bindMeshLayout(b.vao, b.vertices.id, b.indices.id)
		b.boundVertexCapacity, b.boundIndexCapacity = b.vertices.capacity, b.indices.capacity
	}
	if !b.uploaded {
		b.placements.upload(len(b.Transforms)*64, unsafe.Pointer(&b.Transforms[0]))
		b.uploaded = true
	}
	b.references.upload(len(b.visible)*4, unsafe.Pointer(&b.visible[0]))
	b.commands.upload(len(b.drawCommands)*indexedDrawStride, unsafe.Pointer(&b.drawCommands[0]))
	const materialStride = int(unsafe.Sizeof([5]uint32{}))
	b.materials.upload(len(b.drawMaterials)*materialStride, unsafe.Pointer(&b.drawMaterials[0]))
	if size := len(b.visible) * 192; uint64(size) > b.matrices.bytes {
		b.matrices.upload(max(size, int(b.matrices.bytes)*2), nil)
	}

	gl.UseProgram(p.compute)
	gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, 0, b.placements.id)
	gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, 1, b.references.id)
	gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, 2, b.matrices.id)
	gl.UniformMatrix4fv(0, 1, false, &s.View[0])
	gl.UniformMatrix4fv(4, 1, false, &s.projection[0])
	gl.Uniform3fv(8, 1, &s.cameraEye[0])
	relative := int32(0)
	if s.cameraValid && s.cameraView == s.View {
		relative = 1
	}
	gl.Uniform1i(9, relative)
	gl.Uniform1ui(10, uint32(len(b.visible)))
	gl.DispatchCompute(uint32((len(b.visible)+63)/64), 1, 1)
	gl.MemoryBarrier(gl.SHADER_STORAGE_BARRIER_BIT)

	program := p.draw
	if program == 0 {
		program = p.bound
	}
	bindIndirect := func() {
		gl.UseProgram(program)
		if p.materialAttribute {
			bindDrawMaterial(b.vao, b.materials.id, int32(materialStride))
		} else {
			gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, 3, b.materials.id)
		}
		gl.Uniform4fv(0, 1, &s.ClipPlane[0])
		gl.Uniform3fv(1, 1, &s.LightDir[0])
		gl.Uniform1f(2, s.Ambient)
		gl.Uniform3fv(3, 1, &s.FogColor[0])
		gl.Uniform2f(4, s.FogStart, s.FogEnd)
		if translucent {
			s.blend(true)
			gl.DepthMask(false)
			gl.Disable(gl.CULL_FACE)
		} else {
			gl.Disable(gl.BLEND)
			gl.FrontFace(gl.CW)
			gl.CullFace(gl.BACK)
		}
		gl.BindVertexArray(b.vao)
		gl.BindBuffer(gl.DRAW_INDIRECT_BUFFER, b.commands.id)
	}
	indirectBound := false
	for _, run := range b.runs {
		if run.serial >= 0 {
			if indirectBound {
				gl.BindBuffer(gl.DRAW_INDIRECT_BUFFER, 0)
				gl.UseProgram(s.prog)
				s.worldUniformsValid = false
				indirectBound = false
			} else {
				gl.UseProgram(s.prog)
				s.worldUniformsValid = false
			}
			b.drawSerialTranslucentOne(s, b.draws[run.serial])
			continue
		}
		if !indirectBound {
			bindIndirect()
			indirectBound = true
		}
		if !translucent {
			if run.cull {
				gl.Enable(gl.CULL_FACE)
			} else {
				gl.Disable(gl.CULL_FACE)
			}
		}
		if !p.materialAttribute {
			gl.Uniform1i(6, int32(run.first))
		}
		run.textures.bind()
		gl.MultiDrawElementsIndirectWithOffset(gl.TRIANGLES, run.index, uintptr(run.first*indexedDrawStride), int32(run.count), 0)
		drawCalls++
	}
	if indirectBound {
		gl.BindBuffer(gl.DRAW_INDIRECT_BUFFER, 0)
		if !translucent {
			gl.Disable(gl.CULL_FACE)
			gl.FrontFace(gl.CCW)
		}
		gl.UseProgram(s.prog)
		s.worldUniformsValid = false
	}
}

func (b *MapBatch) releaseGeometry() {
	if b.vao != 0 {
		gl.DeleteVertexArrays(1, &b.vao)
		b.vao, b.boundVertexCapacity, b.boundIndexCapacity = 0, 0, 0
	}
	b.vertices.delete()
	b.indices.delete()
	b.meshes = nil
}

const mapCS = `#version 450 core
layout(local_size_x=64) in;
struct Pose { mat4 world; mat4 mv; mat4 mvp; };
layout(std430,binding=0) readonly buffer Worlds { mat4 worlds[]; };
layout(std430,binding=1) readonly buffer Visible { uint ids[]; };
layout(std430,binding=2) writeonly buffer Poses { Pose poses[]; };
layout(location=0) uniform mat4 view;
layout(location=4) uniform mat4 projection;
layout(location=8) uniform vec3 eye;
layout(location=9) uniform int relative;
layout(location=10) uniform uint count;
void main() {
 uint i=gl_GlobalInvocationID.x;
 if (i>=count) return;
 mat4 world=worlds[ids[i]];
 precise mat4 mv=view*world;
 if (relative != 0) {
  dvec3 delta=dvec3(world[3].xyz)-dvec3(eye);
  for (int j=0; j<3; j++)
   mv[3][j]=float(delta.x*double(view[0][j])+delta.y*double(view[1][j])+delta.z*double(view[2][j]));
 }
 precise mat4 mvp=projection*mv;
 poses[i]=Pose(world,mv,mvp);
}`

const mapVS = `#version 450 core
#extension GL_ARB_shader_draw_parameters : require
` + mapVertex

const mapVertex = `layout(location=0) in vec3 pos;
layout(location=1) in vec3 nrm;
layout(location=2) in vec2 uv;
layout(location=3) in vec2 uv2;
layout(location=0) uniform vec4 clipPlane;
layout(location=1) uniform vec3 lightDir;
layout(location=2) uniform float ambient;
#ifdef DRAW_MATERIAL_ATTRIBUTE
layout(location=4) in uvec4 drawMaterial;
flat out uvec3 material;
#else
layout(location=6) uniform int firstDraw;
flat out int material;
#endif
struct Pose { mat4 world; mat4 mv; mat4 mvp; };
layout(std430,binding=2) readonly buffer Poses { Pose poses[]; };
out vec2 vUV, vUV2;
out float vDepth, vDiffuse;
void main() {
#ifdef DRAW_MATERIAL_ATTRIBUTE
 Pose p=poses[int(drawMaterial.w)+gl_InstanceID];
 material=drawMaterial.xyz;
#else
 Pose p=poses[gl_BaseInstanceARB+gl_InstanceID];
 material=firstDraw+gl_DrawIDARB;
#endif
 vec4 local=vec4(pos,1);
 gl_Position=p.mvp*local;
 gl_ClipDistance[0]=dot(p.world*local,clipPlane);
 vDepth=(p.mv*local).z;
 vDiffuse=clamp(ambient+max(0.0,dot(normalize((p.world*vec4(nrm,0)).xyz),-normalize(lightDir))),0.0,1.0);
 vUV=uv; vUV2=uv2;
}`

const mapFS = `#version 450 core
#extension GL_ARB_bindless_texture : require
` + mapFragment

const mapBoundFS = `#version 450 core
#define MAP_BOUND
layout(binding=16) uniform sampler2D mapTextures[16];
` + mapFragment

const mapFragment = `
layout(location=3) uniform vec3 fogColor;
layout(location=4) uniform vec2 fogRange;
#ifdef DRAW_MATERIAL_ATTRIBUTE
flat in uvec3 material;
#else
layout(std430,binding=3) readonly buffer Materials { uint data[]; };
flat in int material;
#endif
in vec2 vUV, vUV2;
in float vDepth, vDiffuse;
out vec4 frag;
void main() {
#ifdef DRAW_MATERIAL_ATTRIBUTE
 vec4 c=sampleDrawTexture(material.x,vUV);
 vec3 lighting=vec3(vDiffuse);
 if (material.y==0xffffffffu) lighting=vec3(1.0);
 else if (material.y!=0u) lighting=sampleDrawTexture(material.y-1u,vUV2).rgb;
 if (c.a <= uintBitsToFloat(material.z)) discard;
 c.rgb*=lighting;
#else
 int at=material*5;
#ifdef MAP_BOUND
 vec4 c=texture(mapTextures[data[at]],vUV);
 if (c.a <= uintBitsToFloat(data[at+4])) discard;
 uint light=data[at+2];
 if (light==0xffffffffu) {}
 else if (light!=0u) c.rgb*=texture(mapTextures[light-1u],vUV2).rgb;
 else c.rgb*=vDiffuse;
#else
 vec4 c=texture(sampler2D(uvec2(data[at],data[at+1])),vUV);
 if (c.a <= uintBitsToFloat(data[at+4])) discard;
 uvec2 light=uvec2(data[at+2],data[at+3]);
 if (all(equal(light,uvec2(0xffffffffu)))) {}
 else if (any(notEqual(light,uvec2(0)))) c.rgb*=texture(sampler2D(light),vUV2).rgb;
 else c.rgb*=vDiffuse;
#endif
#endif
 if (fogRange.y > fogRange.x) {
  float f=clamp((fogRange.y-vDepth)/(fogRange.y-fogRange.x),0.0,1.0);
  c.rgb=mix(fogColor,c.rgb,f);
 }
 frag=c;
}`
