package render

import (
	"fmt"
	"log"
	"math"
	"slices"
	"strings"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

const packedMapTextureCount = 16
const packedMapRecordTexels = 4
const packedMapMaxPosePages = 8

const packedMapVS = `#version 330 core
layout(location=0) in vec3 position;
layout(location=1) in vec3 normal;
layout(location=2) in vec2 uv;
layout(location=3) in vec2 uv2;
layout(location=4) in uint record;
#ifdef POSE_PAGES
uniform usamplerBuffer placements[8];
uniform int recordsPerPage;
uvec4 poseTexel(int page,int i) {
	switch(page) {
	case 0:return texelFetch(placements[0],i);
	case 1:return texelFetch(placements[1],i);
	case 2:return texelFetch(placements[2],i);
	case 3:return texelFetch(placements[3],i);
	case 4:return texelFetch(placements[4],i);
	case 5:return texelFetch(placements[5],i);
	case 6:return texelFetch(placements[6],i);
	default:return texelFetch(placements[7],i);
	}
}
#else
uniform usamplerBuffer placements;
uvec4 poseTexel(int page,int i) { return texelFetch(placements,i); }
#endif
uniform mat4 view, projection;
uniform vec4 cameraEye;
uniform uint imageIDs[16];
uniform int imageCount;
uniform vec4 clipPlane;
uniform vec3 lightDir;
uniform float ambient;
out vec2 vUV, vUV2;
out float vDepth, vDiffuse;
flat out vec3 vMaterial;
int imageSlot(uint id) {
	for (int slot=0; slot<imageCount; slot++) {
		if (imageIDs[slot]==id) return slot;
	}
	return 0;
}
void main() {
	int localRecord=int(record);
	int page=0;
	#ifdef POSE_PAGES
	page=localRecord/recordsPerPage;
	localRecord-=page*recordsPerPage;
	#endif
	int i=localRecord*4;
	uvec4 x=poseTexel(page,i), y=poseTexel(page,i+1);
	uvec4 z=poseTexel(page,i+2), t=poseTexel(page,i+3);
	mat4 world=mat4(vec4(uintBitsToFloat(x.xyz),0),vec4(uintBitsToFloat(y.xyz),0),
	                vec4(uintBitsToFloat(z.xyz),0),vec4(uintBitsToFloat(t.xyz),1));
	uvec4 material=uvec4(x.w,y.w,z.w,t.w);
	vec4 absolute=world*vec4(position,1);
	vec4 eyeSpace;
	if (cameraEye.w==0.0) {
		eyeSpace=view*absolute;
	} else {
		vec3 delta=mat3(view)*(world[3].xyz-cameraEye.xyz);
		eyeSpace=vec4(mat3(view)*(mat3(world)*position)+delta,1.0);
	}
	gl_Position=projection*eyeSpace;
	vDepth=eyeSpace.z;
	float lighting=uintBitsToFloat(material.w);
	bool clipped=any(notEqual(clipPlane,vec4(0.0)));
	vDiffuse=1.0;
	if (clipped || lighting==-1.0) {
		if (clipped) gl_ClipDistance[0]=dot(absolute,clipPlane);
		if (lighting==-1.0) {
			vec3 n=normalize((world*vec4(normal,0)).xyz);
			vDiffuse=clamp(ambient+max(0.0,dot(n,-normalize(lightDir))),0.0,1.0);
		}
	}
	vMaterial=vec3(imageSlot(material.x), lighting, uintBitsToFloat(material.z));
	if (lighting==0.0) vMaterial.y=float(imageSlot(material.y));
	vUV=uv; vUV2=uv2;
}
`

const packedMapFS = `#version 330 core
uniform sampler2D images[16];
uniform vec3 fogColor;
uniform vec2 fogRange;
in vec2 vUV, vUV2;
in float vDepth, vDiffuse;
flat in vec3 vMaterial;
out vec4 frag;
vec4 sampleMaterial(int slot, vec2 uv, vec2 dx, vec2 dy) {
	switch(slot) {
	case 0:return textureGrad(images[0],uv,dx,dy);
	case 1:return textureGrad(images[1],uv,dx,dy);
	case 2:return textureGrad(images[2],uv,dx,dy);
	case 3:return textureGrad(images[3],uv,dx,dy);
	case 4:return textureGrad(images[4],uv,dx,dy);
	case 5:return textureGrad(images[5],uv,dx,dy);
	case 6:return textureGrad(images[6],uv,dx,dy);
	case 7:return textureGrad(images[7],uv,dx,dy);
	case 8:return textureGrad(images[8],uv,dx,dy);
	case 9:return textureGrad(images[9],uv,dx,dy);
	case 10:return textureGrad(images[10],uv,dx,dy);
	case 11:return textureGrad(images[11],uv,dx,dy);
	case 12:return textureGrad(images[12],uv,dx,dy);
	case 13:return textureGrad(images[13],uv,dx,dy);
	case 14:return textureGrad(images[14],uv,dx,dy);
	default:return textureGrad(images[15],uv,dx,dy);
	}
}
void main() {
	vec2 dx=dFdx(vUV), dy=dFdy(vUV), dx2=dFdx(vUV2), dy2=dFdy(vUV2);
	vec4 color=sampleMaterial(int(vMaterial.x),vUV,dx,dy);
	if (color.a <= vMaterial.z) discard;
	if (vMaterial.y >= 0.0)
		color.rgb *= sampleMaterial(int(vMaterial.y),vUV2,dx2,dy2).rgb;
	else if (vMaterial.y == -1.0)
		color.rgb *= vDiffuse;
	if (fogRange.y > fogRange.x) {
		float f=clamp((fogRange.y-vDepth)/(fogRange.y-fogRange.x),0.0,1.0);
		color.rgb=mix(fogColor,color.rgb,f);
	}
	frag=color;
}
`

type packedMapShader struct {
	tried                               bool
	program                             uint32
	clip, light, ambient, fog, fogRange int32
	imageIDs, imageCount                int32
	view, projection, eye               int32
	recordsPerPage, pageCount           int
}

func (p *packedMapShader) init(translucent bool) error {
	name := "packed map"
	if translucent {
		name = "packed translucent map"
	}
	vertex := packedMapVS
	recordsPerPage := coreTextureBufferTexels / packedMapRecordTexels
	p.recordsPerPage, p.pageCount = recordsPerPage, 1
	usePages := recordsPerPage < defaultMapMaxVertices/vertexSize
	// Bind the pages simultaneously so a sorted translucent pass never
	// has to reorder or split draws as their placements cross pages.
	if usePages {
		p.pageCount = packedMapMaxPosePages
		vertex = strings.Replace(vertex, "#version 330 core\n", "#version 330 core\n#define POSE_PAGES 1\n", 1)
	}
	program, err := Program(name, vertex, packedMapFS)
	if err != nil {
		return err
	}
	p.program = program
	location := func(name string) int32 { return gl.GetUniformLocation(program, gl.Str(name+"\x00")) }
	p.clip, p.light, p.ambient = location("clipPlane"), location("lightDir"), location("ambient")
	p.fog, p.fogRange = location("fogColor"), location("fogRange")
	p.view, p.projection, p.eye = location("view"), location("projection"), location("cameraEye")
	p.imageIDs, p.imageCount = location("imageIDs[0]"), location("imageCount")
	var old int32
	gl.GetIntegerv(gl.CURRENT_PROGRAM, &old)
	gl.UseProgram(program)
	var units [packedMapTextureCount]int32
	for i := range units {
		units[i] = int32(i)
	}
	gl.Uniform1iv(location("images[0]"), int32(len(units)), &units[0])
	if usePages {
		gl.Uniform1i(location("recordsPerPage"), int32(recordsPerPage))
		for page := range packedMapMaxPosePages {
			gl.Uniform1i(location(fmt.Sprintf("placements[%d]", page)), int32(packedMapTextureCount+page))
		}
	} else {
		gl.Uniform1i(location("placements"), packedMapTextureCount)
	}
	gl.UseProgram(uint32(old))
	return nil
}

type packedMapMaterial struct {
	mesh              *Mesh
	texture, lightmap *Texture
	unlit             bool
	alpha             float32
}

type packedMapKey struct {
	packedMapMaterial
	placement uint32
}

type packedMapLocation struct {
	vertex int32
	index  uintptr
	record uint32
}

type mapStorage struct {
	id         uint32
	size, used int
}

func (b *mapStorage) reserve(want int) bool {
	if want <= b.size {
		return false
	}
	size := max(want, max(64<<10, b.size*2))
	var id uint32
	gl.GenBuffers(1, &id)
	gl.NamedBufferData(id, size, nil, gl.STATIC_DRAW)
	if b.id != 0 {
		copyMapBuffer(b.id, id, 0, 0, b.used)
		gl.DeleteBuffers(1, &b.id)
	}
	removeGPUBytes(uint64(b.size))
	addGPUBytes(uint64(size))
	b.id, b.size = id, size
	return true
}

func copyMapBuffer(from, to uint32, fromOffset, toOffset, size int) {
	gl.BindBuffer(gl.COPY_READ_BUFFER, from)
	gl.BindBuffer(gl.COPY_WRITE_BUFFER, to)
	gl.CopyBufferSubData(gl.COPY_READ_BUFFER, gl.COPY_WRITE_BUFFER, fromOffset, toOffset, size)
	gl.BindBuffer(gl.COPY_READ_BUFFER, 0)
	gl.BindBuffer(gl.COPY_WRITE_BUFFER, 0)
}

func (b *mapStorage) close() {
	if b.id != 0 {
		gl.DeleteBuffers(1, &b.id)
		removeGPUBytes(uint64(b.size))
	}
}

type packedMapRun struct {
	start        int
	kind         uint32
	cull         bool
	textures     [packedMapTextureCount]*Texture
	textureCount int
}

func (r *packedMapRun) texture(t *Texture) (int, bool) {
	if t == nil {
		return -1, true
	}
	for i := 0; i < r.textureCount; i++ {
		if r.textures[i] == t {
			return i, true
		}
	}
	if r.textureCount == len(r.textures) {
		return 0, false
	}
	i := r.textureCount
	r.textureCount++
	r.textures[i] = t
	return i, true
}

type packedMap struct {
	vertices, indices, attributes mapStorage
	vao                           uint32
	passes                        [2]packedMapPass
	poses                         []packedMapPoses
	static                        []bool
	bound                         [3]uint32
	locations                     map[packedMapMaterial]map[uint32]packedMapLocation
	locationCount                 int
	indexOffsets                  map[*Mesh]int
	attributeData                 []uint32
}

type packedMapVisible struct {
	key      packedMapKey
	location packedMapLocation
}

type packedMapPoses struct {
	storage mapStorage
	texture uint32
	records [][packedMapRecordTexels * 4]float32
	valid   []bool
	lo, hi  int
}

// Each camera keeps its own draw order over the shared placement buffer.
type packedMapPass struct {
	visible     []packedMapVisible
	draws       []mapDraw
	ids         []uint32
	translucent bool
	counts      []int32
	offsets     []uintptr
	bases       []int32
	runs        []packedMapRun
}

func (p *packedMapPass) location(batch *packedMap, index int, key packedMapKey, locations map[uint32]packedMapLocation, maxRecords int) (packedMapLocation, bool) {
	if index < len(p.visible) && p.visible[index].key == key {
		return p.visible[index].location, true
	}
	location, ok := batch.location(key, locations, maxRecords)
	if ok {
		entry := packedMapVisible{key, location}
		if index == len(p.visible) {
			p.visible = append(p.visible, entry)
		} else {
			p.visible[index] = entry
		}
	}
	return location, ok
}

func (p *packedMapPoses) set(record int, world *M4, key *packedMapKey) {
	if n := record + 1 - len(p.records); n > 0 {
		p.records = slices.Grow(p.records, n)[:record+1]
		p.valid = slices.Grow(p.valid, n)[:record+1]
		clear(p.valid[record+1-n:])
	}
	// Leave each row's fourth component available for material data.
	data := &p.records[record]
	if p.valid[record] && *(*[3]float32)(data[0:3]) == *(*[3]float32)(world[0:3]) &&
		*(*[3]float32)(data[4:7]) == *(*[3]float32)(world[4:7]) &&
		*(*[3]float32)(data[8:11]) == *(*[3]float32)(world[8:11]) &&
		*(*[3]float32)(data[12:15]) == *(*[3]float32)(world[12:15]) {
		return
	}
	p.valid[record] = true
	p.lo, p.hi = min(p.lo, record), max(p.hi, record+1)
	for i := 0; i < 16; i += 4 {
		copy(data[i:i+3], world[i:i+3])
	}
	data[3], data[7] = math.Float32frombits(diffuseTexture(key.texture).ID), 0
	data[11], data[15] = key.alpha, -1
	if key.lightmap != nil {
		data[7], data[11], data[15] = math.Float32frombits(key.lightmap.ID), NativeWorldAlphaRef(true), 0
	} else if key.unlit {
		data[15] = -2
	}
}

func (p *packedMapPoses) bind(unit uint32) {
	recordBytes := int(unsafe.Sizeof(p.records[0]))
	// Visibility can discover a handful of new placements per frame. Preserve
	// the existing records across growth and upload only the modified range.
	previousBuffer := p.storage.id
	p.storage.reserve(len(p.records) * recordBytes)
	if p.lo < p.hi {
		gl.NamedBufferSubData(p.storage.id, p.lo*recordBytes, (p.hi-p.lo)*recordBytes, unsafe.Pointer(&p.records[p.lo]))
	}
	p.storage.used = len(p.records) * recordBytes
	reattach := p.texture != 0 && previousBuffer != p.storage.id
	bindBufferTexture(unit, gl.RGBA32UI, p.storage.id, &p.texture)
	if reattach {
		gl.TexBuffer(gl.TEXTURE_BUFFER, gl.RGBA32UI, p.storage.id)
	}
	p.lo, p.hi = len(p.records), 0
}

func (p *packedMapPoses) close() {
	if p.texture != 0 {
		gl.DeleteTextures(1, &p.texture)
	}
	p.storage.close()
}

func (p *packedMap) location(key packedMapKey, locations map[uint32]packedMapLocation, maxRecords int) (packedMapLocation, bool) {
	if loc, ok := locations[key.placement]; ok {
		return loc, true
	}
	m := key.mesh
	indexBytes := int(m.Count) * int(m.indexBytes)
	vertexBytes := int(m.bytes) - indexBytes
	if !m.immutable || vertexBytes <= 0 || vertexBytes%vertexSize != 0 || indexBytes <= 0 || p.locationCount >= maxRecords ||
		p.vertices.used+vertexBytes > defaultMapMaxVertices {
		return packedMapLocation{}, false
	}
	indexOffset, resident := p.indexOffsets[m]
	if !resident {
		indexOffset = (p.indices.used + 3) &^ 3
		if indexOffset+indexBytes > defaultMapMaxIndices {
			return packedMapLocation{}, false
		}
		if p.indices.reserve(indexOffset + indexBytes) {
			p.bound = [3]uint32{}
		}
		copyMapBuffer(m.ebo, p.indices.id, 0, indexOffset, indexBytes)
		p.indices.used = indexOffset + indexBytes
		if p.indexOffsets == nil {
			p.indexOffsets = make(map[*Mesh]int)
		}
		p.indexOffsets[m] = indexOffset
	}
	loc := packedMapLocation{int32(p.vertices.used / vertexSize), uintptr(indexOffset), uint32(p.locationCount)}
	vertexCount := vertexBytes / vertexSize
	attrBytes := vertexCount * 4
	// A buffer name can be reused after more than one growth in one plan.
	// Invalidate the VAO even if the final name matches its old name.
	verticesGrew := p.vertices.reserve(p.vertices.used + vertexBytes)
	attributesGrew := p.attributes.reserve(p.attributes.used + attrBytes)
	if verticesGrew || attributesGrew {
		p.bound = [3]uint32{}
	}
	copyMapBuffer(m.vbo, p.vertices.id, 0, p.vertices.used, vertexBytes)
	if cap(p.attributeData) < vertexCount {
		p.attributeData = make([]uint32, vertexCount)
	}
	data := p.attributeData[:vertexCount]
	for i := range data {
		data[i] = loc.record
	}
	gl.NamedBufferSubData(p.attributes.id, p.attributes.used, attrBytes, unsafe.Pointer(&data[0]))
	p.vertices.used += vertexBytes
	p.attributes.used += attrBytes
	locations[key.placement] = loc
	p.locationCount++
	return loc, true
}

func (b *MapBatch) drawPacked(s *Scene3D, translucent bool) bool {
	if !core33 || s.Shadow || len(b.draws) < 4 || coreTextureBufferTexels < packedMapRecordTexels {
		return false
	}

	p := &b.packed
	viewSlot := 0
	if s.ClipPlane != [4]float32{} {
		viewSlot = 1
	}
	pass := &p.passes[viewSlot]
	shader := &s.packedMapProgram
	if translucent {
		shader = &s.packedTranslucentMapProgram
	}
	if !shader.tried {
		shader.tried = true
		if err := shader.init(translucent); err != nil {
			log.Printf("initialize packed map renderer: %v", err)
		}
	}
	if shader.program == 0 {
		return false
	}
	if pass.translucent != translucent || !slices.Equal(pass.draws, b.draws) || !slices.Equal(pass.ids, b.visible) {
		clear(pass.draws)
		pass.draws, pass.ids = pass.draws[:0], pass.ids[:0]
		if !b.preparePacked(pass, translucent, shader.recordsPerPage*shader.pageCount) {
			return false
		}
		pass.draws = append(pass.draws, b.draws...)
		pass.ids = append(pass.ids, b.visible...)
		pass.translucent = translucent
	}
	pageSize := shader.recordsPerPage
	pages := (p.locationCount + pageSize - 1) / pageSize
	if len(p.poses) < pages {
		p.poses = slices.Grow(p.poses, pages-len(p.poses))[:pages]
	}
	if b.staticTransformPrefix != 0 && len(p.static) < p.locationCount {
		end := len(p.static)
		p.static = slices.Grow(p.static, p.locationCount-end)[:p.locationCount]
		clear(p.static[end:])
	}
	var usedPages uint32
	identity := Identity()
	for i := range pass.visible {
		entry := &pass.visible[i]
		record := int(entry.location.record)
		page := record / pageSize
		usedPages |= 1 << page
		static := entry.key.placement < uint32(b.staticTransformPrefix)
		if static && p.static[record] {
			continue
		}
		world := &identity
		if entry.key.lightmap == nil {
			world = &b.Transforms[entry.key.placement]
		}
		if world[3] != 0 || world[7] != 0 || world[11] != 0 || world[15] != 1 {
			return false
		}
		p.poses[page].set(record-page*pageSize, world, &entry.key)
		if static {
			p.static[record] = true
		}
	}
	if p.vao == 0 {
		gl.CreateVertexArrays(1, &p.vao)
	}
	buffers := [3]uint32{p.vertices.id, p.indices.id, p.attributes.id}
	if p.bound != buffers {
		bindMeshLayout(p.vao, p.vertices.id, p.indices.id)
		gl.VertexArrayVertexBuffer(p.vao, 1, p.attributes.id, 0, 4)
		gl.VertexArrayAttribIFormat(p.vao, 4, 1, gl.UNSIGNED_INT, 0)
		gl.VertexArrayAttribBinding(p.vao, 4, 1)
		gl.EnableVertexArrayAttrib(p.vao, 4)
		p.bound = buffers
	}

	if !translucent {
		s.blend(false)
	}
	gl.UseProgram(shader.program)
	gl.UniformMatrix4fv(shader.view, 1, false, &s.View[0])
	gl.UniformMatrix4fv(shader.projection, 1, false, &s.projection[0])
	relative := float32(0)
	if s.cameraValid && s.View == s.cameraView {
		relative = 1
	}
	gl.Uniform4f(shader.eye, s.cameraEye[0], s.cameraEye[1], s.cameraEye[2], relative)
	gl.Uniform4fv(shader.clip, 1, &s.ClipPlane[0])
	gl.Uniform3f(shader.light, s.LightDir[0], s.LightDir[1], s.LightDir[2])
	gl.Uniform1f(shader.ambient, s.Ambient)
	gl.Uniform3f(shader.fog, s.FogColor[0], s.FogColor[1], s.FogColor[2])
	gl.Uniform2f(shader.fogRange, s.FogStart, s.FogEnd)
	for page := range pages {
		if usedPages&(1<<page) != 0 {
			p.poses[page].bind(uint32(packedMapTextureCount + page))
		}
	}
	gl.BindVertexArray(p.vao)
	var bound [packedMapTextureCount]*Texture
	gl.FrontFace(gl.CCW)
	gl.Disable(gl.CULL_FACE)
	var cull bool
	for i, run := range pass.runs {
		var ids [packedMapTextureCount]uint32
		for slot, tex := range run.textures[:run.textureCount] {
			ids[slot] = tex.ID
			if tex != bound[slot] {
				gl.BindTextureUnit(uint32(slot), tex.ID)
				bound[slot] = tex
			}
		}
		gl.Uniform1uiv(shader.imageIDs, int32(run.textureCount), &ids[0])
		gl.Uniform1i(shader.imageCount, int32(run.textureCount))
		end := len(pass.counts)
		if i+1 < len(pass.runs) {
			end = pass.runs[i+1].start
		}
		if cull != run.cull {
			if run.cull {
				beginModelFaces(true)
			} else {
				endModelFaces(true)
			}
			cull = run.cull
		}
		gl.MultiDrawElementsBaseVertexWithOffsets(gl.TRIANGLES, &pass.counts[run.start], run.kind, &pass.offsets[run.start], int32(end-run.start), &pass.bases[run.start])
		drawCalls++
	}
	endModelFaces(pass.runs[len(pass.runs)-1].cull)
	gl.UseProgram(s.prog)
	s.worldUniformsValid = false
	return true
}

func (b *MapBatch) preparePacked(pass *packedMapPass, translucent bool, maxRecords int) bool {
	p := &b.packed
	pass.counts, pass.bases, pass.offsets, pass.runs = pass.counts[:0], pass.bases[:0], pass.offsets[:0], pass.runs[:0]
	if p.locations == nil {
		p.locations = make(map[packedMapMaterial]map[uint32]packedMapLocation)
	}
	for _, draw := range b.draws {
		material := packedMapMaterial{draw.mesh, draw.tex, draw.lightmap, draw.unlit, draw.alpha}
		locations := p.locations[material]
		if locations == nil {
			locations = make(map[uint32]packedMapLocation)
			p.locations[material] = locations
		}
		kind, cull := draw.mesh.indexType, !translucent && draw.lightmap == nil && draw.mesh.CullBack
		if len(pass.runs) == 0 || pass.runs[len(pass.runs)-1].kind != kind || pass.runs[len(pass.runs)-1].cull != cull {
			pass.runs = append(pass.runs, packedMapRun{start: len(pass.counts), kind: kind, cull: cull})
		}
		run := &pass.runs[len(pass.runs)-1]
		texture := diffuseTexture(draw.tex)
		oldCount := run.textureCount
		_, dOK := run.texture(texture)
		_, lOK := run.texture(draw.lightmap)
		if !dOK || !lOK {
			run.textureCount = oldCount
			pass.runs = append(pass.runs, packedMapRun{start: len(pass.counts), kind: kind, cull: cull})
			run = &pass.runs[len(pass.runs)-1]
			run.texture(texture)
			run.texture(draw.lightmap)
		}
		for _, id := range b.visible[draw.first : draw.first+draw.count] {
			key := packedMapKey{material, id}
			loc, ok := pass.location(p, len(pass.counts), key, locations, maxRecords)
			if !ok {
				return false
			}

			pass.counts = append(pass.counts, draw.mesh.Count)
			pass.bases = append(pass.bases, loc.vertex)
			pass.offsets = append(pass.offsets, loc.index)
		}
	}
	clear(pass.visible[len(pass.counts):])
	pass.visible = pass.visible[:len(pass.counts)]
	return len(pass.runs) < len(pass.counts)
}

func (p *packedMap) close() {
	if p.vao != 0 {
		gl.DeleteVertexArrays(1, &p.vao)
	}
	for i := range p.poses {
		p.poses[i].close()
	}
	p.vertices.close()
	p.indices.close()
	p.attributes.close()
	*p = packedMap{}
}
