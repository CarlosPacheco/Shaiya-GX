package vulkan

import (
	"fmt"
	"math"
	"slices"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/d3d11"
	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	vk "github.com/bbredesen/go-vk"
)

func (x *dxDevice) render(f *Frame, clear [4]float32) error {
	if f.err != nil {
		return f.err
	}
	for _, pass := range f.texturePasses {
		if err := x.render(pass.frame, pass.clear); err != nil {
			return err
		}
	}
	if err := x.record(f, clear); err != nil {
		return err
	}
	f.depthReady = f.depthRequested
	f.releaseTexturePasses(true)
	return nil
}

func (x *dxDevice) record(f *Frame, clear [4]float32) error {
	x.d.Forget()
	x.uniformsSet = false
	d := f.dx.(*dxFrame)
	f.markDraws()
	if f.marksActors() && !f.writeAlpha {
		clear[3] = 1 // opaque except where actors mark themselves
	}
	if f.background != nil {
		clear = *f.background
	}
	if err := x.upload(f); err != nil {
		return err
	}
	color, depth := d.color, d.depth
	if f.scaled != nil {
		color, depth = d.sceneColor, d.sceneDepth
	}
	drawColor, drawDepth := color, depth
	if d.samples > 1 {
		drawColor, drawDepth = d.msColor, d.msDepth
	}
	sw, sh := f.SceneSize()
	bind := func() {
		x.d.Unbind()
		x.d.Targets(drawColor, drawDepth)
		x.d.Viewport(0, 0, sw, sh)
		if s := f.sceneScissor; s.Extent.Width != 0 && s.Extent.Height != 0 {
			x.d.Scissor(int(s.Offset.X), int(s.Offset.Y), int(s.Extent.Width), int(s.Extent.Height))
		}
	}
	bind()
	x.d.Clear(drawColor, clear, drawDepth, f.depth)
	first := 0
	for _, c := range f.colorCopies {
		if c.before > first {
			if err := x.draw(f, f.meshes[first:c.before]); err != nil {
				return err
			}
		}
		x.d.Unbind()
		x.d.Targets(nil, nil)
		if d.samples > 1 {
			x.d.Resolve(color, drawColor)
		}
		if image, ok := c.texture.dx.(*d3d11.Image); ok {
			x.d.Copy(image, color, int(c.region.Offset.X), int(c.region.Offset.Y), int(c.region.Extent.Width), int(c.region.Extent.Height))
		}
		bind()
		first = c.before
	}
	if end := f.sceneEnd(); end > first {
		if err := x.draw(f, f.meshes[first:end]); err != nil {
			return err
		}
	}
	x.d.Unbind()
	x.d.Targets(nil, nil)
	if d.samples > 1 {
		x.d.Resolve(color, drawColor)
		if f.readsDepth() {
			if err := x.blit("depthms", nil, depth, drawDepth, sw, sh); err != nil {
				return err
			}
		}
	}
	w, h := f.Size()
	if f.scaled != nil {
		if err := x.blit("color", d.color, nil, color, w, h); err != nil {
			return err
		}
		if err := x.blit("depth", nil, d.depth, depth, w, h); err != nil {
			return err
		}
	}
	if err := x.postProcess(f); err != nil {
		return err
	}
	if err := x.drawOverlays(f); err != nil {
		return err
	}
	if f.brightness >= 0 {
		exponent := [1]float32{shaders.BrightnessExponent(f.brightness)}
		if err := x.screen(f, "toned", "tone.frag", w, h, bytesOf(exponent[:]), d.color); err != nil {
			return err
		}
	}
	x.d.Unbind()
	x.d.Targets(nil, nil)
	return nil
}

func (x *dxDevice) upload(f *Frame) error {
	if len(f.instances) > 0 {
		if err := x.stream(&x.instances, d3d11.VertexBuffer, bytesOf(f.instances)); err != nil {
			return err
		}
	}
	if len(f.meshIndices) > 0 {
		if err := x.stream(&x.streamVertices, d3d11.VertexBuffer, f.meshVertices); err != nil {
			return err
		}
		if err := x.stream(&x.streamIndices, d3d11.IndexBuffer, bytesOf(f.meshIndices)); err != nil {
			return err
		}
	}
	if len(f.packedIndices) > 0 {
		if err := x.stream(&x.packedIndices, d3d11.IndexBuffer, bytesOf(f.packedIndices)); err != nil {
			return err
		}
	}
	if len(f.packedRecords) > 0 {
		if err := x.stream(&x.packedRecords, d3d11.RawBuffer, f.packedRecordBytes()); err != nil {
			return err
		}
	}
	if len(f.clothPositions) > 0 {
		if err := x.stream(&x.cloth, d3d11.RawBuffer, bytesOf(f.clothPositions)); err != nil {
			return err
		}
	}
	if len(f.skinInstances) > 0 {
		palettes := bytesOf(f.skinPalettes)
		if len(palettes) == 0 {
			palettes = make([]byte, 64)
		}
		if err := x.stream(&x.crowdPalettes, d3d11.RawBuffer, palettes); err != nil {
			return err
		}
	}
	return nil
}

func dxBlend(f vk.BlendFactor) uint32 {
	switch f {
	case vk.BLEND_FACTOR_ZERO:
		return d3d11.Zero
	case vk.BLEND_FACTOR_SRC_COLOR:
		return d3d11.SrcColor
	case vk.BLEND_FACTOR_ONE_MINUS_SRC_COLOR:
		return d3d11.InvSrcColor
	case vk.BLEND_FACTOR_DST_COLOR:
		return d3d11.DstColor
	case vk.BLEND_FACTOR_ONE_MINUS_DST_COLOR:
		return d3d11.InvDstColor
	case vk.BLEND_FACTOR_SRC_ALPHA:
		return d3d11.SrcAlpha
	case vk.BLEND_FACTOR_ONE_MINUS_SRC_ALPHA:
		return d3d11.InvSrcAlpha
	case vk.BLEND_FACTOR_DST_ALPHA:
		return d3d11.DstAlpha
	case vk.BLEND_FACTOR_ONE_MINUS_DST_ALPHA:
		return d3d11.InvDstAlpha
	case vk.BLEND_FACTOR_SRC_ALPHA_SATURATE:
		return d3d11.SrcAlphaSat
	}
	return d3d11.One
}

func (x *dxDevice) source(name string) string {
	s, err := d3d11.ShaderSource(name)
	if err != nil {
		panic(err) // embedded at build time
	}
	return s
}

func (x *dxDevice) scenePipeline(key scenePipelineKey, writeAlpha bool) (*d3d11.Pipeline, error) {
	cached := key
	// The sample count lives in the targets, not in D3D state.
	cached.samples = 0
	if writeAlpha {
		cached.samples = 1
	}
	if p := x.scene[cached]; p != nil {
		return p, nil
	}
	state := key.raster
	vertex, fragment := "scene.vert", "scene.frag"
	if state.MapMaterial {
		vertex, fragment = "map.vert", "map.frag"
	}
	if key.skinned {
		vertex = "skin.vert"
	}
	elements := []d3d11.Element{
		{Semantic: "TEXCOORD", Index: 0, Format: d3d11.FormatRGB32Float},
		{Semantic: "TEXCOORD", Index: 1, Format: d3d11.FormatRGB32Float, Offset: 12},
		{Semantic: "TEXCOORD", Index: 2, Format: d3d11.FormatRG32Float, Offset: 24},
		{Semantic: "TEXCOORD", Index: 3, Format: d3d11.FormatRG32Float, Offset: 32},
	}
	if key.skinned {
		elements[3].Format = d3d11.FormatRGB32Float
		elements = append(elements, d3d11.Element{Semantic: "TEXCOORD", Index: 4, Format: d3d11.FormatRGBA8UInt, Offset: 44})
	}
	if key.instanced && !key.skinned {
		vertex = "scene_instanced.vert"
		if state.MapMaterial {
			vertex = "map_instanced.vert"
		}
		for column, name := range []string{"TEXCOORD4_", "TEXCOORD8_", "TEXCOORD12_"} {
			for row := range 4 {
				elements = append(elements, d3d11.Element{Semantic: name, Index: uint32(row), Format: d3d11.FormatRGBA32Float,
					Slot: 1, Offset: 64*column + 16*row, PerInstance: true})
			}
		}
	}
	if state.ClothInstanced {
		vertex = "cloth_instanced.vert"
		elements[0] = d3d11.Element{Semantic: "TEXCOORD", Format: d3d11.FormatR32UInt, Slot: 1,
			Offset: int(unsafe.Offsetof(MeshInstance{}.ClothOffset)), PerInstance: true}
	}
	if key.instanced && state.InstanceColor {
		vertex, fragment = "scene_colored.vert", "scene_colored.frag"
		// One attribute for both UVs keeps the layout within 16 attributes,
		// the limit of Wine's Direct3D; they are adjacent in the vertex.
		elements[2].Format = d3d11.FormatRGBA32Float
		elements = slices.Delete(elements, 3, 4)
		elements = append(elements, d3d11.Element{Semantic: "TEXCOORD", Index: 16, Format: d3d11.FormatRGBA32Float,
			Slot: 1, Offset: int(unsafe.Offsetof(MeshInstance{}.Color)), PerInstance: true})
	}
	if key.instanced && key.skinned {
		vertex = "skin_crowd.vert"
	}
	if key.water {
		fragment = "water.frag"
	}
	if key.terrainOverlay {
		vertex, fragment = "terrain_overlay.vert", "terrain_overlay.frag"
	}
	blend := sceneBlend(state, writeAlpha, key.markActor)
	depth := d3d11.CompareLessEqual
	if state.ReverseZ {
		depth = d3d11.CompareGreaterEqual
	}
	if state.DepthEqual {
		depth = d3d11.CompareEqual
	}
	p, err := x.shaders.Pipeline(d3d11.PipelineDesc{
		Vertex: x.source(vertex), Fragment: x.source(fragment), Elements: elements,
		Blend: blend.BlendEnable, Src: dxBlend(blend.SrcColorBlendFactor), Dst: dxBlend(blend.DstColorBlendFactor),
		SrcAlpha: dxBlend(blend.SrcAlphaBlendFactor), DstAlpha: dxBlend(blend.DstAlphaBlendFactor),
		WriteMask: uint8(blend.ColorWriteMask),
		DepthTest: state.DepthTest, DepthWrite: state.DepthWrite, DepthFunc: depth,
		CullBack: state.CullBack, FrontCCW: state.Clockwise, Lines: state.Lines, DepthBias: state.DepthBias,
	})
	if err != nil {
		return nil, fmt.Errorf("%s + %s: %w", vertex, fragment, err)
	}
	x.scene[cached] = p
	return p, nil
}

func (x *dxDevice) draw(f *Frame, draws []sceneDraw) error {
	sun := x.fallback // white decodes past the far plane: everything lit
	if f.sunShadow != nil {
		if image, ok := f.sunShadow.dx.(*d3d11.Image); ok {
			sun = image
		}
	}
	for i := range draws {
		draw := &draws[i]
		if draw.packed != nil {
			if err := x.packedDraw(f, draw, sun); err != nil {
				return err
			}
			continue
		}
		if draw.raster.EffectKeyframes || (draw.mapTextureCount != 0 && !draw.terrainOverlay) {
			return fmt.Errorf("DirectX 11 received a batched draw")
		}
		p, err := x.scenePipeline(draw.pipelineKey(), f.writeAlpha)
		if err != nil {
			return err
		}
		x.d.Use(p)
		if !x.uniformsSet || x.lastUniforms != draw.uniforms {
			if err := x.uniforms.Write(bytesOf(unsafe.Slice(&draw.uniforms, 1))); err != nil {
				return err
			}
			x.lastUniforms, x.uniformsSet = draw.uniforms, true
		}
		x.d.Constants(8, x.uniforms)
		if draw.palette != 0 {
			pose := f.palettes[draw.palette-1]
			if err := x.palette.Write(bytesOf(f.paletteMatrices[pose.first : pose.first+pose.count])); err != nil {
				return err
			}
			x.d.Constants(9, x.palette)
		}
		for slot, texture := range draw.material.Textures {
			register, image := int(sceneTextureBinding(slot)), x.fallback
			sampler := 0
			if draw.material.Repeat[slot] {
				sampler |= 1
			}
			if draw.material.NearestMip[slot] {
				sampler |= 2
			}
			if slot == sceneTextureCount-1 {
				sampler, image = 4, x.emptyTerrain
			}
			if texture != nil {
				image, _ = texture.dx.(*d3d11.Image)
			}
			x.d.Texture(register, image, x.samplers[sampler])
		}
		x.d.Texture(sunShadowBinding, sun, x.samplers[0])
		if draw.terrainOverlay {
			x.overlayTextures(f, draw)
		}
		instances, firstInstance := max(1, int(draw.instanceCount)), draw.instanceFirst
		if draw.raster.ClothInstanced {
			x.d.VertexData(clothPositionsBinding, x.cloth)
		}
		if draw.instanceCount != 0 && draw.skinned() {
			// SV_InstanceID ignores the first instance: upload this draw's slice.
			data := bytesOf(f.skinInstances[draw.instanceFirst : draw.instanceFirst+int(draw.instanceCount)])
			if err := x.stream(&x.crowdInstances, d3d11.RawBuffer, data); err != nil {
				return err
			}
			x.d.VertexData(0, x.crowdInstances)
			x.d.VertexData(1, x.crowdPalettes)
			firstInstance = 0
		} else if draw.instanceCount != 0 {
			x.d.VertexBuffer(1, x.instances, meshInstanceStride)
		}
		stride := meshStride
		vertices, indices, wide := x.streamVertices, x.streamIndices, true
		if draw.mesh != nil {
			m := draw.mesh.dx.(*dxMesh)
			vertices, indices, wide = m.vertices, m.indices, m.wide
			if draw.mesh.skinned {
				stride = skinStride
			}
		}
		if draw.composed {
			indices, wide = x.packedIndices, true
		}
		x.d.VertexBuffer(0, vertices, stride)
		x.d.IndexBuffer(indices, wide)
		if draw.indirectCount == 0 {
			x.d.DrawIndexed(int(draw.count), instances, int(draw.first), int(draw.baseVertex), firstInstance)
			continue
		}
		for _, c := range f.indirect[draw.indirectFirst : draw.indirectFirst+draw.indirectCount] {
			x.d.DrawIndexed(int(c.IndexCount), int(c.InstanceCount), int(c.FirstIndex), int(c.VertexOffset), int(c.FirstInstance))
		}
	}
	return nil
}

func (x *dxDevice) spritePipeline(blend SpriteBlend, writeAlpha bool) (*d3d11.Pipeline, error) {
	index := int(blend) * 2
	mask := uint8(7)
	if writeAlpha {
		index, mask = index+1, 0xf
	}
	if p := x.sprites[index]; p != nil {
		return p, nil
	}
	var v SpriteVertex
	src, dst := d3d11.SrcAlpha, d3d11.InvSrcAlpha
	switch blend {
	case SpriteAdd:
		src, dst = d3d11.One, d3d11.One
	case SpriteAddAlpha:
		dst = d3d11.One
	}
	p, err := x.shaders.Pipeline(d3d11.PipelineDesc{
		Vertex: x.source("sprite.vert"), Fragment: x.source("sprite.frag"),
		Elements: []d3d11.Element{
			{Semantic: "TEXCOORD", Index: 0, Format: d3d11.FormatRG32Float, Offset: int(unsafe.Offsetof(v.Position))},
			{Semantic: "TEXCOORD", Index: 1, Format: d3d11.FormatRG32Float, Offset: int(unsafe.Offsetof(v.UV))},
			{Semantic: "TEXCOORD", Index: 2, Format: d3d11.FormatRGBA32Float, Offset: int(unsafe.Offsetof(v.Color))},
			{Semantic: "TEXCOORD", Index: 3, Format: d3d11.FormatRG32Float, Offset: int(unsafe.Offsetof(v.Label))},
			{Semantic: "TEXCOORD", Index: 4, Format: d3d11.FormatR32UInt, Offset: int(unsafe.Offsetof(v.TextureSlot))},
		},
		Blend: true, Src: src, Dst: dst, SrcAlpha: src, DstAlpha: dst, WriteMask: mask,
	})
	if err != nil {
		return nil, err
	}
	x.sprites[index] = p
	return p, nil
}

func (x *dxDevice) sprite(batches []spriteBatch, writeAlpha bool) error {
	for i := range batches {
		batch := &batches[i]
		p, err := x.spritePipeline(batch.blend, writeAlpha)
		if err != nil {
			return err
		}
		x.d.Use(p)
		if err := x.push.Write(bytesOf(unsafe.Slice(&batch.state, 1))); err != nil {
			return err
		}
		x.d.Constants(0, x.push)
		for slot, sample := range batch.samples {
			image := x.views[sample.ImageView]
			sampler := 0
			switch sample.Sampler {
			case dxRepeat:
				sampler = 1
			case dxPoint:
				sampler = 4
			}
			x.d.Texture(slot, image, x.samplers[sampler])
		}
		if err := x.stream(&x.quad, d3d11.VertexBuffer, bytesOf(batch.vertices[:spriteBatchEnd(batches, i)])); err != nil {
			return err
		}
		x.d.VertexBuffer(0, x.quad, spriteStride)
		x.d.Draw(spriteBatchEnd(batches, i), 0)
	}
	return nil
}

// spriteBatchEnd is a batch's own vertex count: its slice runs on into the
// batches recorded after it.
func spriteBatchEnd(batches []spriteBatch, i int) int {
	if i+1 < len(batches) {
		return int(batches[i+1].first - batches[i].first)
	}
	return len(batches[i].vertices)
}

func (x *dxDevice) drawOverlays(f *Frame) error {
	d := f.dx.(*dxFrame)
	w, h := f.Size()
	bind := func() {
		x.d.Unbind()
		x.d.Targets(d.color, d.depth)
		x.d.Viewport(0, 0, w, h)
	}
	bind()
	// Multisampled scenes draw their interface geometry with one sample.
	for i := range f.meshes[f.sceneEnd():] {
		f.meshes[f.sceneEnd()+i].samples = vk.SAMPLE_COUNT_1_BIT
	}
	first := 0
	for _, overlay := range f.overlays {
		if err := x.sprite(f.batches[first:overlay.sprites], f.writeAlpha); err != nil {
			return err
		}
		first = overlay.sprites
		s := overlay.scissor
		if s.Extent.Width == 0 {
			continue
		}
		p, err := x.helper("cleardepth")
		if err != nil {
			return err
		}
		x.d.Use(p)
		x.d.Viewport(int(s.Offset.X), int(s.Offset.Y), int(s.Extent.Width), int(s.Extent.Height))
		x.d.Draw(3, 0)
		if overlay.endMesh > overlay.firstMesh {
			v := overlay.viewport
			x.d.Viewport(int(v.X), int(v.Y), int(v.Width), int(v.Height))
			x.d.Scissor(int(s.Offset.X), int(s.Offset.Y), int(s.Extent.Width), int(s.Extent.Height))
			if err := x.draw(f, f.meshes[overlay.firstMesh:overlay.endMesh]); err != nil {
				return err
			}
		}
		bind()
	}
	return x.sprite(f.batches[first:], f.writeAlpha)
}

const dxBlitVertex = `struct O { float2 uv : TEXCOORD0; float4 pos : SV_Position; };
O main(uint id : SV_VertexID) {
	O o;
	o.uv = float2((id << 1) & 2, id & 2);
	o.pos = float4(o.uv.x * 2 - 1, 1 - o.uv.y * 2, 0, 1);
	return o;
}`

// readsDepth reports whether a later pass samples the scene depth.
func (f *Frame) readsDepth() bool {
	return f.scaled != nil || f.temporalInput != nil || f.depthRequested || len(f.lights.Lights) > 0 ||
		f.weatherOn() || f.occlusionNear > 0 || f.rays.Strength > 0
}

// The min keeps wined3d from emitting an invalid load straight into depth.
var dxBlitPixels = map[string]string{
	"color":      `Texture2D t : register(t0); SamplerState s : register(s0); float4 main(float2 uv : TEXCOORD0) : SV_Target { return t.Sample(s, uv); }`,
	"present":    `Texture2D t : register(t0); SamplerState s : register(s0); float4 main(float2 uv : TEXCOORD0) : SV_Target { return float4(t.Sample(s, float2(uv.x, 1 - uv.y)).rgb, 1); }`,
	"depth":      `Texture2D<float> t : register(t0); SamplerState s : register(s0); float main(float2 uv : TEXCOORD0) : SV_Depth { return min(t.SampleLevel(s, uv, 0), 1); }`,
	"depthms":    `Texture2DMS<float> t : register(t0); float main(float2 uv : TEXCOORD0, float4 p : SV_Position) : SV_Depth { return min(t.Load(int2(p.xy), 0), 1); }`,
	"cleardepth": `float main() : SV_Depth { return 1; }`,
}

func (x *dxDevice) helper(name string) (*d3d11.Pipeline, error) {
	if p := x.helpers[name]; p != nil {
		return p, nil
	}
	desc := d3d11.PipelineDesc{Vertex: dxBlitVertex, Fragment: dxBlitPixels[name], WriteMask: 0xf}
	switch name {
	case "depth", "depthms", "cleardepth":
		desc.WriteMask, desc.DepthTest, desc.DepthWrite, desc.DepthFunc = 0, true, true, d3d11.CompareAlways
	}
	p, err := x.shaders.Pipeline(desc)
	if err != nil {
		return nil, fmt.Errorf("%s helper: %w", name, err)
	}
	x.helpers[name] = p
	return p, nil
}

// blit draws source over a whole color or depth target.
func (x *dxDevice) blit(name string, color, depth, source *d3d11.Image, width, height int) error {
	p, err := x.helper(name)
	if err != nil {
		return err
	}
	x.d.Unbind()
	x.d.Targets(color, depth)
	x.d.Viewport(0, 0, width, height)
	x.d.Use(p)
	sampler := 0
	if name == "depth" {
		sampler = 4
	}
	x.d.Texture(0, source, x.samplers[sampler])
	x.d.Draw(3, 0)
	x.d.Unbind()
	x.d.Targets(nil, nil)
	return nil
}

func (x *dxDevice) scratch(f *Frame, name string, width, height int) (*d3d11.Image, error) {
	d := f.dx.(*dxFrame)
	if i := d.images[name]; i != nil {
		return i, nil
	}
	i, err := x.d.NewColorTarget(width, height, 1)
	if err != nil {
		return nil, err
	}
	d.images[name] = i
	return i, nil
}

func (x *dxDevice) screenPipeline(fragment string, blend bool) (*d3d11.Pipeline, error) {
	name := fragment
	if blend {
		name += "+blend"
	}
	if p := x.helpers[name]; p != nil {
		return p, nil
	}
	desc := d3d11.PipelineDesc{Vertex: x.source("fullscreen.vert"), Fragment: x.source(fragment), WriteMask: 0xf}
	if blend {
		// As Vulkan's composite state: source colour times itself over the target.
		desc.Blend, desc.Src, desc.Dst, desc.SrcAlpha, desc.DstAlpha = true, d3d11.SrcColor, d3d11.One, d3d11.One, d3d11.Zero
		desc.WriteMask = 7
	}
	p, err := x.shaders.Pipeline(desc)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fragment, err)
	}
	x.helpers[name] = p
	return p, nil
}

func (x *dxDevice) constants(data []byte) error {
	var block [128]byte
	copy(block[:], data)
	if err := x.push.Write(block[:]); err != nil {
		return err
	}
	x.d.Constants(0, x.push)
	return nil
}

// screenDraw runs a fullscreen shader over a bound target.
func (x *dxDevice) screenDraw(target *d3d11.Image, p *d3d11.Pipeline, inputs []*d3d11.Image) {
	x.d.Unbind()
	x.d.Targets(target, nil)
	x.d.Viewport(0, 0, target.W, target.H)
	x.d.Use(p)
	for slot, input := range inputs {
		x.d.Texture(slot, input, x.samplers[0])
	}
}

// screen renders a fullscreen shader into a named scratch image.
func (x *dxDevice) screen(f *Frame, name, fragment string, width, height int, push []byte, inputs ...*d3d11.Image) error {
	out, err := x.scratch(f, name, width, height)
	if err != nil {
		return err
	}
	p, err := x.screenPipeline(fragment, false)
	if err != nil {
		return err
	}
	if err := x.constants(push); err != nil {
		return err
	}
	x.screenDraw(out, p, inputs)
	x.d.Draw(3, 0)
	x.d.Unbind()
	x.d.Targets(nil, nil)
	return nil
}

// filter replaces the frame color with a shader's output.
func (x *dxDevice) filter(f *Frame, name, fragment string, push []byte, inputs ...*d3d11.Image) error {
	d := f.dx.(*dxFrame)
	w, h := f.Size()
	if err := x.screen(f, name, fragment, w, h, push, inputs...); err != nil {
		return err
	}
	x.d.Copy(d.color, d.images[name], 0, 0, w, h)
	return nil
}

func floats(v ...float32) []byte { return bytesOf(v) }

func (x *dxDevice) postProcess(f *Frame) error {
	d := f.dx.(*dxFrame)
	w, h := f.Size()
	hw, hh := (w+1)/2, (h+1)/2
	if f.fxaa {
		if err := x.filter(f, "fxaa", "fxaa.frag", nil, d.color); err != nil {
			return err
		}
	}
	if f.temporalInput != nil {
		if err := x.temporal(f); err != nil {
			return err
		}
	}
	if f.depthRequested && d.annotation != nil {
		x.d.Copy(d.annotation, d.depth, 0, 0, w, h)
		if a := f.hoverArea; a.Extent.Width != 0 {
			if err := x.probe(&d.hover, dxHoverSide, d.annotation, int(a.Offset.X), int(a.Offset.Y)); err != nil {
				return err
			}
		}
	}
	if len(f.lights.Lights) > 0 && f.depth == 0 {
		if err := x.nightLights(f); err != nil {
			return err
		}
	}
	if f.weatherOn() && f.depth == 0 {
		v := f.weather
		if f.occlusionNear > 0 {
			v.keepMark = 1
		}
		values := [32]float32{
			v.Right[0], v.Right[1], v.Right[2], v.TanHalf,
			v.Up[0], v.Up[1], v.Up[2], v.Near,
			v.Forward[0], v.Forward[1], v.Forward[2], v.Seconds,
			v.Eye[0], v.Eye[1], v.Eye[2], v.Kind,
			v.Falling, v.Settled, v.Lightning, v.keepMark,
			v.Haze[0], v.Haze[1], v.Haze[2], v.HazeEnd,
			v.Far, 0, v.FogRamp, v.Fog,
			v.Sun[0], v.Sun[1], v.Sun[2], v.FogStart,
		}
		if err := x.screen(f, "weatherLayer", "weather.frag", hw, hh, bytesOf(values[:]), d.color, d.depth, d.color); err != nil {
			return err
		}
		values[25] = 1
		if err := x.filter(f, "weather", "weather.frag", bytesOf(values[:]), d.color, d.depth, d.images["weatherLayer"]); err != nil {
			return err
		}
	}
	if f.occlusionNear > 0 && f.depth == 0 {
		args := func(mode uint32) []byte {
			return bytesOf([]uint32{math.Float32bits(f.occlusionNear), math.Float32bits(f.occlusionTan), mode})
		}
		if err := x.screen(f, "occlusionLayer", "ambient_occlusion.frag", hw, hh, args(0), d.color, d.depth, d.color); err != nil {
			return err
		}
		if err := x.filter(f, "occlusion", "ambient_occlusion.frag", args(1), d.color, d.depth, d.images["occlusionLayer"]); err != nil {
			return err
		}
	}
	if r := f.rays; r.Strength > 0 && f.depth == 0 {
		args := func(mode float32) []byte {
			return floats(r.X, r.Y, r.Strength, mode, r.Color[0], r.Color[1], r.Color[2], float32(w)/float32(h))
		}
		if err := x.screen(f, "raysLayer", "sun_rays.frag", (w+3)/4, (h+3)/4, args(0), d.color, d.depth, d.color); err != nil {
			return err
		}
		if err := x.filter(f, "rays", "sun_rays.frag", args(1), d.color, d.depth, d.images["raysLayer"]); err != nil {
			return err
		}
	}
	if f.glow > 0 {
		half, err := x.scratch(f, "downsample", max(1, w/2), max(1, h/2))
		if err != nil {
			return err
		}
		if err := x.blit("color", half, nil, d.color, half.W, half.H); err != nil {
			return err
		}
		level := uint32(f.glow)
		if err := x.screen(f, "glow", "glow.frag", half.W, half.H, bytesOf([]uint32{0, level, 0}), half); err != nil {
			return err
		}
		p, err := x.screenPipeline("glow.frag", true)
		if err != nil {
			return err
		}
		if err := x.constants(bytesOf([]uint32{1, level, 0})); err != nil {
			return err
		}
		x.screenDraw(d.color, p, []*d3d11.Image{d.images["glow"]})
		x.d.Draw(3, 0)
	}
	if f.distortion > 0 {
		push := bytesOf([]uint32{math.Float32bits(f.distortion), math.Float32bits(f.distortionPhase), f.distortionSeed})
		if err := x.filter(f, "distortion", "distortion.frag", push, d.color); err != nil {
			return err
		}
	}
	return nil
}

func (x *dxDevice) nightLights(f *Frame) error {
	d := f.dx.(*dxFrame)
	c := f.lights
	w, h := f.Size()
	layer, err := x.scratch(f, "lightLayer", (w+1)/2, (h+1)/2)
	if err != nil {
		return err
	}
	out, err := x.scratch(f, "light", w, h)
	if err != nil {
		return err
	}
	values := func(l NightLight, mode float32) []byte {
		return floats(
			c.Right[0], c.Right[1], c.Right[2], c.TanHalfY*float32(w)/float32(h),
			c.Up[0], c.Up[1], c.Up[2], c.TanHalfY,
			c.Forward[0], c.Forward[1], c.Forward[2], c.Near,
			c.Eye[0], c.Eye[1], c.Eye[2], c.Far,
			l.Pos[0], l.Pos[1], l.Pos[2], l.Radius,
			l.Color[0], l.Color[1], l.Color[2], mode,
		)
	}
	// The lights add up in a cleared half resolution buffer.
	add, err := x.screenPipeline("night_lights.frag", true)
	if err != nil {
		return err
	}
	x.d.Unbind()
	x.d.Clear(layer, [4]float32{}, nil, 0)
	x.screenDraw(layer, add, []*d3d11.Image{d.color, d.depth, d.color})
	for _, l := range c.Lights {
		if rect, ok := lightRect(c, l, uint32(layer.W), uint32(layer.H)); ok {
			x.d.Scissor(int(rect.Offset.X), int(rect.Offset.Y), int(rect.Extent.Width), int(rect.Extent.Height))
			if err := x.constants(values(l, 0)); err != nil {
				return err
			}
			x.d.Draw(3, 0)
		}
	}
	// Then over a copy of the scene, which keeps its alpha.
	x.d.Unbind()
	x.d.Targets(nil, nil)
	x.d.Copy(out, d.color, 0, 0, w, h)
	x.screenDraw(out, add, []*d3d11.Image{d.color, d.depth, layer})
	if err := x.constants(values(NightLight{}, 1)); err != nil {
		return err
	}
	x.d.Draw(3, 0)
	x.d.Unbind()
	x.d.Targets(nil, nil)
	x.d.Copy(d.color, out, 0, 0, w, h)
	return nil
}

func (x *dxDevice) temporal(f *Frame) error {
	d := f.dx.(*dxFrame)
	w, h := f.Size()
	if f.temporal == nil {
		for i := range d.history {
			var err error
			if d.history[i][0], err = x.d.NewColorTarget(w, h, 1); err != nil {
				return err
			}
			if d.history[i][1], err = x.d.NewDepthTarget(w, h, 1); err != nil {
				return err
			}
		}
		f.temporal = &temporalAA{}
	}
	t, frame := f.temporal, *f.temporalInput
	last := [2]*d3d11.Image{d.color, d.depth}
	if t.valid && frame.params.historyValid != 0 {
		last = d.history[1-t.index]
	} else {
		frame.params.historyValid = 0
	}
	const name = "temporal"
	p := x.helpers[name]
	if p == nil {
		var err error
		p, err = x.shaders.Pipeline(d3d11.PipelineDesc{Vertex: x.source("fullscreen.vert"), Fragment: x.source("temporal.frag"),
			WriteMask: 0xf, DepthTest: true, DepthWrite: true, DepthFunc: d3d11.CompareAlways})
		if err != nil {
			return err
		}
		x.helpers[name] = p
	}
	if err := x.constants(bytesOf(unsafe.Slice(&frame.params, 1))); err != nil {
		return err
	}
	next := d.history[t.index]
	x.d.Unbind()
	x.d.Targets(next[0], next[1])
	x.d.Viewport(0, 0, w, h)
	x.d.Use(p)
	for slot, input := range []*d3d11.Image{d.color, d.depth, last[0], last[1]} {
		x.d.Texture(slot, input, x.samplers[4*(slot%2)])
	}
	x.d.Draw(3, 0)
	x.d.Unbind()
	x.d.Targets(nil, nil)
	x.d.Copy(d.color, next[0], 0, 0, w, h)
	x.d.Copy(d.depth, next[1], 0, 0, w, h)
	t.last, t.valid, t.index = frame, true, 1-t.index
	return nil
}

// packedStoreBuffer is the GPU copy of a PackedStore.
type packedStoreBuffer struct {
	buffer  *d3d11.Buffer
	version int
}

func (b *packedStoreBuffer) close() { b.buffer.Close() }

func (x *dxDevice) packedDraw(f *Frame, draw *sceneDraw, sun *d3d11.Image) error {
	store := draw.packed.store
	held, _ := store.dx.(*packedStoreBuffer)
	if held == nil {
		held = &packedStoreBuffer{}
		store.dx = held
	}
	if held.version != store.version {
		if err := x.stream(&held.buffer, d3d11.RawBuffer, store.vertices); err != nil {
			return err
		}
		held.version = store.version
	}
	state := draw.raster
	key := draw.pipelineKey()
	key.samples = 0
	if f.writeAlpha {
		key.samples = 1
	}
	p := x.packed[key]
	if p == nil {
		blend := sceneBlend(state, f.writeAlpha, false)
		depth := d3d11.CompareLessEqual
		if state.ReverseZ {
			depth = d3d11.CompareGreaterEqual
		}
		var err error
		p, err = x.shaders.Pipeline(d3d11.PipelineDesc{
			Vertex: x.source("packed_map.vert"), Fragment: x.source("packed_map.frag"),
			Blend: blend.BlendEnable, Src: dxBlend(blend.SrcColorBlendFactor), Dst: dxBlend(blend.DstColorBlendFactor),
			SrcAlpha: dxBlend(blend.SrcAlphaBlendFactor), DstAlpha: dxBlend(blend.DstAlphaBlendFactor),
			WriteMask: uint8(blend.ColorWriteMask),
			DepthTest: state.DepthTest, DepthWrite: state.DepthWrite, DepthFunc: depth,
			CullBack: state.CullBack, FrontCCW: state.Clockwise, DepthBias: state.DepthBias,
		})
		if err != nil {
			return fmt.Errorf("packed map: %w", err)
		}
		if x.packed == nil {
			x.packed = map[scenePipelineKey]*d3d11.Pipeline{}
		}
		x.packed[key] = p
	}
	x.d.Use(p)
	if !x.uniformsSet || x.lastUniforms != draw.uniforms {
		if err := x.uniforms.Write(bytesOf(unsafe.Slice(&draw.uniforms, 1))); err != nil {
			return err
		}
		x.lastUniforms, x.uniformsSet = draw.uniforms, true
	}
	x.d.Constants(8, x.uniforms)
	for slot := range packedTextures {
		image, sampler := x.fallback, 0
		if slot < draw.packed.count {
			t := draw.packed.textures[slot]
			if t.Repeat {
				sampler |= 1
			}
			if t.NearestMip {
				sampler |= 2
			}
			if t.Image != nil {
				image, _ = t.Image.dx.(*d3d11.Image)
			}
		}
		x.d.Texture(slot, image, x.samplers[sampler])
	}
	x.d.Texture(sunShadowBinding, sun, x.samplers[0])
	x.d.VertexData(0, held.buffer)
	x.d.VertexData(1, x.packedRecords)
	x.d.IndexBuffer(x.packedIndices, true)
	x.d.DrawIndexed(int(draw.count), 1, int(draw.first), 0, 0)
	return nil
}

// overlayTextures binds the mask and tile of every layer. Masks share one
// sampler and tiles another, taken from the first layer.
func (x *dxDevice) overlayTextures(f *Frame, draw *sceneDraw) {
	layers := f.mapTextures[draw.mapTextureFirst : draw.mapTextureFirst+draw.mapTextureCount]
	var images [2 * 7]*d3d11.Image
	for i, t := range layers {
		images[i] = x.fallback
		if t.Image != nil {
			images[i], _ = t.Image.dx.(*d3d11.Image)
		}
	}
	x.d.ArrayTextures(16, images[:])
	for slot := range 2 {
		sampler := 0
		if layers[slot].Repeat {
			sampler |= 1
		}
		if layers[slot].NearestMip {
			sampler |= 2
		}
		x.d.Sampler(12+slot, x.samplers[sampler])
	}
}
