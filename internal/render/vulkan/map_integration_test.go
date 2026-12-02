//go:build integration

package vulkan

import (
	"bytes"
	"image/color"
	"os"
	"testing"
	"unsafe"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	vk "github.com/bbredesen/go-vk"
)

func TestPackedMapDrawsKeepGeometryAndTextures(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("set GX_VULKAN_TEST=1 to run tests on a Vulkan 1.3 adapter")
	}
	d, err := Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if d.MapBatchLimit() < 2 {
		t.Skip("adapter does not support the Vulkan map batch")
	}
	frame, err := d.NewFrame(16, 16, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	var geometry MapGeometry
	defer geometry.Close()
	var meshes []*Mesh
	var draws []MapBatchDraw
	var placements []MeshInstance
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	uniforms := SceneUniforms{
		Model: identity, ModelView: identity, ModelViewProjection: identity,
		LightAmbient: [4]float32{0, -1, 0, 1}, FogTileAlpha: [4]float32{0, 0, 0, -1},
	}
	raster := MeshRaster{MapMaterial: true}
	clear := [4]float32{0, 0, 0, 1}
	for i, pixels := range [][]byte{{255, 0, 0, 128}, {0, 255, 0, 128}} {
		vertices := make([][10]float32, 4+i*3000)
		x := float32(i - 1)
		copy(vertices, [][10]float32{
			{x, -1, .5, 0, 1}, {x + 1, -1, .5, 0, 1},
			{x + 1, 1, .5, 0, 1}, {x, 1, .5, 0, 1},
		})
		mesh, err := d.NewMesh(unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*meshStride),
			[]uint32{0, 1, 2, 0, 2, 3})
		if err != nil {
			t.Fatal(err)
		}
		defer mesh.Close()
		meshes = append(meshes, mesh)
		texture, err := d.NewSpriteTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: pixels}})
		if err != nil {
			t.Fatal(err)
		}
		defer texture.Close()
		r, ok := geometry.Include(mesh, 1<<20, 1<<20)
		if !ok {
			t.Fatal("pack map geometry")
		}
		draws = append(draws, MapBatchDraw{Range: r, First: i, Count: 1, Texture: MapBatchTexture{Image: texture}})
		placements = append(placements, MeshInstance{Model: identity, ModelView: identity, ModelViewProjection: identity})
		frame.AddMesh(mesh, uniforms, MeshMaterial{Textures: [8]*SpriteTexture{texture}}, raster)
	}
	serial, err := frame.Capture(clear)
	if err != nil {
		t.Fatal(err)
	}
	frame.Reset()
	frame.AddMapBatch(&geometry, draws, placements, uniforms, raster)
	batch, err := frame.Capture(clear)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(serial.Pix, batch.Pix) || batch.NRGBAAt(3, 8) != (color.NRGBA{R: 255, A: 255}) ||
		batch.NRGBAAt(12, 8) != (color.NRGBA{G: 255, A: 255}) {
		t.Fatal("packed map draw changed geometry or the selected textures")
	}

	// Overlap different translucent textures to observe the command order.
	frame.Reset()
	raster.Blend = MeshAlpha
	placements[1].ModelViewProjection[12] = -1
	for i, mesh := range meshes {
		uniforms.ModelViewProjection = placements[i].ModelViewProjection
		frame.AddMesh(mesh, uniforms, MeshMaterial{Textures: [8]*SpriteTexture{draws[i].Texture.Image}}, raster)
	}
	serial, err = frame.Capture(clear)
	if err != nil {
		t.Fatal(err)
	}
	frame.Reset()
	frame.AddMapBatch(&geometry, draws, placements, uniforms, raster)
	batch, err = frame.Capture(clear)
	if err != nil {
		t.Fatal(err)
	}
	pixel := batch.NRGBAAt(3, 8)
	if !bytes.Equal(serial.Pix, batch.Pix) || pixel.R == 0 || pixel.G <= pixel.R {
		t.Fatal("packed map draw changed translucent blending order")
	}

	t.Run("shared samplers and distinct materials", func(t *testing.T) {
		const commands = 20
		if d.MapAssetBatchLimit() < commands {
			t.Skip("adapter has a smaller indirect command limit")
		}
		frame.Reset()
		var shared []MapBatchDraw
		uniforms.LightAmbient = [4]float32{-1, 0, 0, .3}
		for i := range commands {
			part := i % len(meshes)
			entry := draws[part]
			entry.MapLit = i%3 == 1
			entry.MapAlpha = -1
			if i%4 == 0 {
				entry.MapAlpha = .6
			}
			shared = append(shared, entry)
			direct := uniforms
			direct.ModelViewProjection = placements[part].ModelViewProjection
			direct.FogTileAlpha[3] = entry.MapAlpha
			if entry.MapLit {
				direct.MaterialFlags[1] = 1
			}
			frame.AddMesh(meshes[part], direct, MeshMaterial{Textures: [8]*SpriteTexture{entry.Texture.Image}}, raster)
		}
		want, err := frame.Capture(clear)
		if err != nil {
			t.Fatal(err)
		}
		frame.Reset()
		frame.AddMapAssetBatch(&geometry, shared, placements, uniforms, raster)
		if len(frame.meshes) != 1 || len(frame.indirect) != commands || len(frame.mapTextures) != 2 {
			t.Fatalf("one packed draw should contain %d commands and two samplers", commands)
		}
		got, err := frame.Capture(clear)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(want.Pix, got.Pix) {
			t.Fatal("shared sampler slots changed draw order, lighting or alpha tests")
		}
	})
}

func TestMapBufferGrowthDefersReleaseUntilFence(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("requires a Vulkan 1.3 adapter")
	}
	d, err := Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	var geometry MapGeometry
	defer geometry.Close()
	newMesh := func(vertices int) *Mesh {
		t.Helper()
		mesh, err := d.NewMesh(make([]byte, vertices*meshStride), []uint32{0, 1, 2})
		if err != nil {
			t.Fatal(err)
		}
		return mesh
	}
	first, second := newMesh(3), newMesh(3000)
	defer first.Close()
	defer second.Close()
	const limit = 1 << 20
	if _, ok := geometry.Include(first, limit, limit); !ok {
		t.Fatal("could not pack first mesh")
	}
	old := geometry.packed.vertex.buffer
	if err := d.submit(&d.commands, vk.SubmitInfo2{}, func(cmd vk.CommandBuffer) {
		vk.CmdBindVertexBuffers(cmd, 0, []vk.Buffer{old}, []vk.DeviceSize{0})
	}); err != nil {
		t.Fatal(err)
	}
	defer d.waitCommands(&d.commands)
	d.lastPresent = &d.commands
	if _, ok := geometry.Include(second, limit, limit); !ok {
		t.Fatal("could not grow packed geometry")
	}
	if !d.commands.active || len(d.commands.retired) != 1 || d.commands.retired[0].buffer != old ||
		geometry.packed.vertex.buffer == old {
		t.Fatal("growth drained the queue or released a buffer still bound by the submission")
	}
	if err := d.waitCommands(&d.commands); err != nil {
		t.Fatal(err)
	}
	if len(d.commands.retired) != 0 {
		t.Fatal("retired Vulkan allocation survived its fence")
	}
}

func TestFieldMeshPoolRetiresAndReusesBuffers(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("requires a Vulkan 1.3 adapter")
	}
	d, err := Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	pool := d.NewMeshBufferPool()
	defer pool.Close()
	frame, err := d.NewFrame(16, 16, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	newMesh := func() *Mesh {
		t.Helper()
		mesh, err := pool.NewMesh(make([]byte, 3*meshStride), []uint32{0, 1, 2})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(mesh.Close)
		return mesh
	}
	first := newMesh()
	vertex, index := first.vertex.buffer, first.index.buffer
	frame.AddMesh(first, SceneUniforms{}, MeshMaterial{}, MeshRaster{})
	first.Close()
	if pool.count != 0 {
		t.Fatal("pool accepted a buffer referenced by a queued draw")
	}
	frame.Reset()
	if pool.count != 2 {
		t.Fatal("retiring the draw did not return the buffers")
	}
	second := newMesh()
	if second.vertex.buffer != vertex || second.index.buffer != index || pool.count != 0 {
		t.Fatal("same-sized stream mesh failed to reuse the idle buffers")
	}
	frame.AddMesh(second, SceneUniforms{}, MeshMaterial{}, MeshRaster{})
	second.Close()
	pool.Close()
	frame.Reset()
	if pool.count != 0 || second.device != nil {
		t.Fatal("retired draw refilled a closed field pool")
	}
}

func TestStreamedMapGeometryKeepsQueuedRangesAndReusesSlots(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("requires a Vulkan 1.3 adapter")
	}
	d, err := Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if d.MapAssetBatchLimit() == 0 {
		t.Skip("adapter does not support Vulkan map batching")
	}
	var geometry StreamedMapGeometry
	defer geometry.Close()
	queued, err := d.NewFrame(16, 16, false)
	if err != nil {
		t.Fatal(err)
	}
	defer queued.Close()
	next, err := d.NewFrame(16, 16, false)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()

	newQuad := func(z float32) *Mesh {
		t.Helper()
		vertices := [4][10]float32{
			{-1, -1, z, 0, 1}, {1, -1, z, 0, 1},
			{1, 1, z, 0, 1}, {-1, 1, z, 0, 1},
		}
		mesh, err := d.NewMesh(unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), 4*meshStride),
			[]uint32{0, 1, 2, 0, 2, 3})
		if err != nil {
			t.Fatal(err)
		}
		return mesh
	}
	first, second, third := newQuad(.5), newQuad(-.5), newQuad(.5)
	defer first.Close()
	defer second.Close()
	defer third.Close()
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	uniforms := SceneUniforms{
		Model: identity, ModelView: identity, ModelViewProjection: identity,
		LightAmbient: [4]float32{0, -1, 0, 1}, FogTileAlpha: [4]float32{0, 0, 0, -1},
	}
	raster := MeshRaster{MapMaterial: true}
	texture, err := d.NewSpriteTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 0, 0, 255}}})
	if err != nil {
		t.Fatal(err)
	}
	defer texture.Close()
	clearColor := [4]float32{0, 0, 0, 1}
	next.AddMesh(first, uniforms, MeshMaterial{Textures: [8]*SpriteTexture{texture}}, raster)
	want, err := next.Capture(clearColor)
	if err != nil {
		t.Fatal(err)
	}
	const vertexLimit = 8 * meshStride
	const indexLimit = 12 * 4
	page, firstRange, ok := queued.IncludeStreamedMapMesh(&geometry, first, vertexLimit, indexLimit)
	if !ok {
		t.Fatal("could not pack first quad")
	}
	queued.AddMapAssetBatch(page, []MapBatchDraw{{
		Range: firstRange, Count: 1, Texture: MapBatchTexture{Image: texture}, MapAlpha: -1,
	}}, []MeshInstance{{Model: identity, ModelView: identity, ModelViewProjection: identity}}, uniforms, raster)
	first.Close()
	geometry.Trim()
	next.Reset()
	_, secondRange, ok := next.IncludeStreamedMapMesh(&geometry, second, vertexLimit, indexLimit)
	if !ok || secondRange.firstIndex == firstRange.firstIndex || secondRange.baseVertex == firstRange.baseVertex {
		t.Fatal("a queued draw's range was prematurely recycled")
	}
	got, err := queued.Capture(clearColor)
	if err != nil {
		t.Fatal(err)
	}
	if want.NRGBAAt(8, 8).R != 255 || !bytes.Equal(want.Pix, got.Pix) {
		t.Fatal("retired source or neighboring mesh changed the queued image")
	}
	if _, _, ok := next.IncludeStreamedMapMesh(&geometry, third, vertexLimit, indexLimit); ok {
		t.Fatal("the page grew beyond its configured limits")
	}
	queued.Reset()
	reusedPage, reused, ok := next.IncludeStreamedMapMesh(&geometry, third, vertexLimit, indexLimit)
	if !ok || reusedPage != page || reused.firstIndex != firstRange.firstIndex || reused.baseVertex != firstRange.baseVertex {
		t.Fatal("reset did not make the retired spans available")
	}
	next.mapPackBytes = mapPackBytes
	if _, _, ok := next.IncludeStreamedMapMesh(&geometry, third, vertexLimit, indexLimit); !ok {
		t.Fatal("exhausted budget hid an already resident mesh")
	}
	fourth := newQuad(.5)
	defer fourth.Close()
	if _, _, ok := next.IncludeStreamedMapMesh(&geometry, fourth, 2*vertexLimit, 2*indexLimit); ok {
		t.Fatal("new mesh bypassed the frame budget")
	}
	if next.WarmStreamedMapMesh(&geometry, fourth, 2*vertexLimit, 2*indexLimit) {
		t.Fatal("prepacking bypassed the frame budget")
	}
	next.Reset()
	if !next.WarmStreamedMapMesh(&geometry, fourth, 2*vertexLimit, 2*indexLimit) || len(next.meshes) != 0 {
		t.Fatal("prepacking queued a draw or did not use the next frame")
	}
	next.mapPackBytes = mapPackBytes
	newPage, _, ok := next.IncludeStreamedMapMesh(&geometry, fourth, 2*vertexLimit, 2*indexLimit)
	if !ok || newPage == page || len(geometry.pages) != 2 {
		t.Fatal("geometry did not grow by adding a page")
	}
	if current, same, ok := next.IncludeStreamedMapMesh(&geometry, third, 2*vertexLimit, 2*indexLimit); !ok || current != page || same != reused {
		t.Fatal("adding a page moved a surviving mesh")
	}
}
