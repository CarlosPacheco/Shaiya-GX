//go:build integration

package vulkan

import (
	"bytes"
	"image/color"
	"os"
	"testing"
	"unsafe"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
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
