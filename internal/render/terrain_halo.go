package render

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

type terrainHalo struct {
	texture                                                    *Texture
	center                                                     V3
	projector                                                  M4
	program                                                    uint32
	uViewProj, uProjector, uView, uClipPlane, uArea, uFogRange int32
	tried                                                      bool
}

// SetTerrainHalo projects the original light texture from the fixed EP5.4
// offset (0x549130). The input position is at the character's feet.
func (s *Scene3D) SetTerrainHalo(texture *Texture, feet V3) {

	if s.UsesDX11() {
		return
	}
	h := &s.terrainHalo
	h.texture = texture
	if texture == nil {
		return
	}

	h.center = feet
	view := LookAtLH(feet.Add(V3{20, 50, 20}), feet, V3{0, 1, 0})
	h.projector = view.Mul(PerspectiveFovLH(math.Pi/4, 1.25, .1, 400))
}

func (s *Scene3D) HasTerrainHalo() bool {
	return s.terrainHalo.texture != nil && (s.UsesVulkan() || s.terrainHalo.program != 0)
}

const terrainHaloVS = `#version 450 core
layout(location=0) in vec3 pos;
uniform mat4 viewProj;
uniform mat4 projector;
uniform mat4 view;
uniform vec4 clipPlane;
out vec4 projected;
out vec2 groundXZ;
out float depth;
void main() {
 vec4 p = vec4(pos,1);
 gl_Position = viewProj*p;
 gl_ClipDistance[0] = dot(p,clipPlane);
 projected = projector*p;
 groundXZ = pos.xz;
 depth = (view*p).z;
}`

const terrainHaloFS = `#version 450 core
layout(binding=0) uniform sampler2D image;
uniform vec4 area;
uniform vec2 fogRange;
in vec4 projected;
in vec2 groundXZ;
in float depth;
out vec4 frag;
void main() {
 if (any(greaterThan(abs(groundXZ-area.xy),area.zw)) || projected.w <= 0.0) discard;
 // Native texture transform scales projected XY by (0.98/0.05) before
 // the D3D scale and bias from clip space to top-down texture coordinates.
 vec2 uv = projected.xy/projected.w * vec2(9.8,-9.8) + .5;
 if (any(lessThan(uv,vec2(0))) || any(greaterThan(uv,vec2(1)))) discard;
 frag = texture(image,uv);
 if (fogRange.y > fogRange.x)
  frag.a *= clamp((fogRange.y-depth)/(fogRange.y-fogRange.x),0.0,1.0);
}`

// Redraw resident terrain cells with the same depth as the base terrain pass.
// The small receiver bounds keep distant slopes out of the projection.
func (s *Scene3D) drawTerrainHalo(m *Mesh, ranges int) {
	h := &s.terrainHalo
	if !s.HasTerrainHalo() || s.Shadow {
		return
	}
	const reach = 16
	x, z := h.center[0], h.center[2]
	if m.boundsValid && (m.maximum[0] < x-reach || m.minimum[0] > x+reach || m.maximum[2] < z-reach || m.minimum[2] > z+reach) {
		return
	}

	style := vulkanSceneStyle{
		mode: 12, projector: h.projector, tint: [4]float32{x, z, reach, reach},
		blend: vulkan.MeshAdditive, depthEqual: true, noDepthWrite: true,
	}
	style.textures[0] = h.texture
	s.queueVulkanRanges(m, Identity(), style, s.vulkanTerrainRanges[:ranges])
	return
}
