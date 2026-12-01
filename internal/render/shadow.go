package render

import (
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// ShadowMap implements the original actor silhouette capture and projected
// alpha pass (0x5484e0..0x548f70, native_render_shaders projected_shadow_ps).
// One reusable target suffices: each capture is projected before the next actor.
//
// The target is an atlas of ShadowTiles 256² tiles: tile 0 holds the local
// character, the others are captured together in one batch (one framebuffer
// switch) and then projected one by one.
type ShadowMap struct {
	viewProj, projector     M4
	bytes                   uint64
	fbo, depth, color, prog uint32
	receiver                *Mesh
	uniforms                shadowUniforms
	saved                   shadowSavedState
}

const (
	shadowTile    = 256
	shadowColumns = 4
	ShadowTiles   = shadowColumns * shadowColumns
	shadowAtlas   = shadowTile * shadowColumns
)

type shadowUniforms struct {
	viewProj, projector, view, clipPlane, fogRange, opacity, alphaRef, tileRect int32
}

type shadowSavedState struct {
	fbo, read         int32
	viewport, scissor [4]int32
	clear             [4]float32
	colorMask         [4]bool
	depth             float64
	scissored         bool
}

const shadowVS = `#version 330 core
layout(location=0) in vec3 pos;
layout(location=2) in vec2 uv;
uniform mat4 viewProj;
uniform mat4 projector;
uniform mat4 view;
uniform vec4 clipPlane;
out vec4 projected;
out float depth;
out vec2 materialUV;
void main() {
 gl_Position = viewProj * vec4(pos,1);
 gl_ClipDistance[0] = dot(vec4(pos,1),clipPlane);
 projected = projector * vec4(pos,1);
 depth = (view * vec4(pos,1)).z;
 materialUV = uv;
}`
const shadowFS = `#version 330 core
layout(binding=0) uniform sampler2D image;
layout(binding=1) uniform sampler2D material;
uniform vec3 fogColor;
uniform vec2 fogRange;
uniform float opacity;
uniform float materialAlphaRef;
uniform vec4 tileRect;
in vec4 projected;
in float depth;
in vec2 materialUV;
out vec4 frag;
void main() {
 if (materialAlphaRef >= 0.0 && texture(material, materialUV).a <= materialAlphaRef) discard;
 vec2 uv = projected.xy / projected.w * .5 + .5;
 if (any(lessThan(uv,vec2(0))) || any(greaterThan(uv,vec2(1)))) discard;
 float a = texture(image, tileRect.xy + uv * tileRect.zw).a * opacity;
 if (fogRange.y > fogRange.x)
  a *= clamp((fogRange.y-depth)/(fogRange.y-fogRange.x),0,1);
 frag = vec4(0,0,0,a);
}`

func NewShadowMap() (*ShadowMap, error) {
	p, err := Program("character shadow", shadowVS, shadowFS)
	if err != nil {
		return nil, err
	}
	m := &ShadowMap{prog: p}
	gl.CreateFramebuffers(1, &m.fbo)
	gl.CreateRenderbuffers(1, &m.depth)
	gl.NamedRenderbufferStorage(m.depth, gl.DEPTH_COMPONENT24, shadowAtlas, shadowAtlas)
	gl.CreateTextures(gl.TEXTURE_2D, 1, &m.color)
	gl.TextureStorage2D(m.color, 1, gl.RGBA8, shadowAtlas, shadowAtlas)
	gl.TextureParameteri(m.color, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TextureParameteri(m.color, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	gl.TextureParameteri(m.color, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TextureParameteri(m.color, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.NamedFramebufferTexture(m.fbo, gl.COLOR_ATTACHMENT0, m.color, 0)
	gl.NamedFramebufferRenderbuffer(m.fbo, gl.DEPTH_ATTACHMENT, gl.RENDERBUFFER, m.depth)
	if status := gl.CheckNamedFramebufferStatus(m.fbo, gl.FRAMEBUFFER); status != gl.FRAMEBUFFER_COMPLETE {
		m.Delete()
		return nil, fmt.Errorf("shadow framebuffer: %#x", status)
	}
	m.receiver = NewStreamMesh()
	u := func(n string) int32 { return gl.GetUniformLocation(p, gl.Str(n+"\x00")) }
	m.uniforms = shadowUniforms{u("viewProj"), u("projector"), u("view"), u("clipPlane"), u("fogRange"), u("opacity"), u("materialAlphaRef"), u("tileRect")}
	m.bytes = shadowAtlas * shadowAtlas * 8
	addGPUBytes(m.bytes)
	return m, nil
}

// Capture preserves the caller's framebuffer, viewport, scissor and clear state.
// The draw callback owns its program, camera and depth state. It uses tile 0.
func (m *ShadowMap) Capture(draw func()) {
	m.BeginTiles()
	m.CaptureTile(0, draw)
	m.EndTiles()
}

// BeginTiles saves the caller's state and binds the atlas.
func (m *ShadowMap) BeginTiles() {
	st := &m.saved
	gl.GetIntegerv(gl.DRAW_FRAMEBUFFER_BINDING, &st.fbo)
	gl.GetIntegerv(gl.READ_FRAMEBUFFER_BINDING, &st.read)
	gl.GetIntegerv(gl.VIEWPORT, &st.viewport[0])
	gl.GetIntegerv(gl.SCISSOR_BOX, &st.scissor[0])
	gl.GetFloatv(gl.COLOR_CLEAR_VALUE, &st.clear[0])
	gl.GetBooleanv(gl.COLOR_WRITEMASK, &st.colorMask[0])
	gl.GetDoublev(gl.DEPTH_CLEAR_VALUE, &st.depth)
	st.scissored = gl.IsEnabled(gl.SCISSOR_TEST)
	gl.BindFramebuffer(gl.FRAMEBUFFER, m.fbo)
	gl.Disable(gl.BLEND)
	gl.DepthMask(true)
	// This target stores silhouette coverage, unlike the opaque scene target.
	gl.ColorMask(true, true, true, true)
	gl.ClearColor(0, 0, 0, 0)
	gl.ClearDepth(1)
	gl.Enable(gl.SCISSOR_TEST)
}

// CaptureTile clears one tile and draws the silhouette into it.
func (m *ShadowMap) CaptureTile(tile int, draw func()) {
	x, y := int32(tile%shadowColumns*shadowTile), int32(tile/shadowColumns*shadowTile)
	gl.Viewport(x, y, shadowTile, shadowTile)
	gl.Scissor(x, y, shadowTile, shadowTile)
	gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
	draw()
	gl.BindFramebuffer(gl.FRAMEBUFFER, m.fbo)
	gl.Viewport(x, y, shadowTile, shadowTile)
	gl.Scissor(x, y, shadowTile, shadowTile)
	gl.ColorMask(true, true, true, true)
}

// EndTiles restores the state saved by BeginTiles.
func (m *ShadowMap) EndTiles() {
	st := &m.saved
	gl.ColorMask(st.colorMask[0], st.colorMask[1], st.colorMask[2], st.colorMask[3])
	gl.BindFramebuffer(gl.DRAW_FRAMEBUFFER, uint32(st.fbo))
	gl.BindFramebuffer(gl.READ_FRAMEBUFFER, uint32(st.read))
	gl.Viewport(st.viewport[0], st.viewport[1], st.viewport[2], st.viewport[3])
	gl.Scissor(st.scissor[0], st.scissor[1], st.scissor[2], st.scissor[3])
	if !st.scissored {
		gl.Disable(gl.SCISSOR_TEST)
	}
	gl.ClearColor(st.clear[0], st.clear[1], st.clear[2], st.clear[3])
	gl.ClearDepth(st.depth)
}

func (m *ShadowMap) Project(s *Scene3D, projector M4, v []Vertex, idx []uint32, opacity float32) {
	m.ProjectTile(s, 0, projector, v, idx, opacity)
}

// ProjectTile projects one atlas tile onto the receiver triangles.
func (m *ShadowMap) ProjectTile(s *Scene3D, tile int, projector M4, v []Vertex, idx []uint32, opacity float32) {
	m.projectTile(s, tile, projector, v, idx, opacity, nil, .5)
}

// ProjectMasked applies the same alpha cutoff as the receiver's material.
func (m *ShadowMap) ProjectMasked(s *Scene3D, projector M4, v []Vertex, idx []uint32, opacity float32, material *Texture) {
	m.projectTile(s, 0, projector, v, idx, opacity, material, .5)
}

func (m *ShadowMap) projectTile(s *Scene3D, tile int, projector M4, v []Vertex, idx []uint32, opacity float32, material *Texture, cutoff float32) {
	m.receiver.Stream(v, idx)
	gl.UseProgram(m.prog)
	u := &m.uniforms
	// Matrices passed to cgo escape; keep them in the map to avoid per-call allocations.
	m.viewProj, m.projector = s.View.Mul(s.depthProjection(s.Proj)), projector
	gl.UniformMatrix4fv(u.viewProj, 1, false, &m.viewProj[0])
	gl.UniformMatrix4fv(u.projector, 1, false, &m.projector[0])
	gl.UniformMatrix4fv(u.view, 1, false, &s.View[0])
	gl.Uniform4fv(u.clipPlane, 1, &s.ClipPlane[0])
	gl.Uniform2f(u.fogRange, s.FogStart, s.FogEnd)
	gl.Uniform1f(u.opacity, opacity)
	const scale = float32(shadowTile) / shadowAtlas
	gl.Uniform4f(u.tileRect, float32(tile%shadowColumns)*scale, float32(tile/shadowColumns)*scale, scale, scale)
	alpha := float32(-1)
	if material != nil {
		alpha = cutoff
		gl.BindTextureUnit(1, material.ID)
	}
	gl.Uniform1f(u.alphaRef, alpha)
	gl.BindTextureUnit(0, m.color)
	gl.Enable(gl.DEPTH_TEST)
	if s.ReverseDepth {
		gl.DepthFunc(gl.GEQUAL)
	} else {
		gl.DepthFunc(gl.LEQUAL)
	}
	gl.DepthMask(false)
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
	gl.Enable(gl.POLYGON_OFFSET_FILL)
	if s.ReverseDepth {
		gl.PolygonOffset(1, 1)
	} else {
		gl.PolygonOffset(-1, -1)
	}
	m.receiver.Draw()
	gl.Disable(gl.POLYGON_OFFSET_FILL)
	gl.Disable(gl.BLEND)
	gl.DepthMask(true)
}

func (m *ShadowMap) Delete() {
	if m == nil {
		return
	}
	m.receiver.Delete()
	gl.DeleteTextures(1, &m.color)
	gl.DeleteFramebuffers(1, &m.fbo)
	gl.DeleteRenderbuffers(1, &m.depth)
	gl.DeleteProgram(m.prog)
	removeGPUBytes(m.bytes)
	m.bytes = 0
}
