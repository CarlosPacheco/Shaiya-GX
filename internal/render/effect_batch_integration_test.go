//go:build integration

package render

import (
	"bytes"
	"os"
	"runtime"
	"testing"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

func TestEffectBatchPreservesBlendingGL(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := platform.Open(platform.Config{Title: "effect batch", Width: 64, Height: 64, Hidden: true, Debug: true})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	if err := Init(true); err != nil {
		t.Fatal(err)
	}
	s, err := NewScene3D()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Delete()
	s.View, s.Proj = Identity(), Identity()
	mesh := NewMesh([]Vertex{{Pos: V3{-.6, -.6, .5}}, {Pos: V3{.6, -.6, .5}}, {Pos: V3{.6, .6, .5}}, {Pos: V3{-.6, .6, .5}}}, []uint32{0, 1, 2, 0, 2, 3})
	defer mesh.Delete()
	texture := Upload(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 255}}})
	defer texture.Delete()
	worlds := []M4{Identity(), Identity(), Identity()}
	worlds[0][12], worlds[1][12], worlds[2][13] = -.2, .2, .2
	colors := [][4]float32{{1, 0, 0, .4}, {0, 1, 0, .6}, {0, 0, 1, .7}}
	draw := func(batched, singleInBatch bool, source, destination int32) ([]byte, int) {
		gl.Viewport(0, 0, 64, 64)
		gl.DepthMask(true)
		gl.ClearColor(.1, .1, .1, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
		s.Begin()
		ResetDrawCalls()
		if batched {
			s.DrawEffectBatch(mesh, texture, worlds, colors, source, destination)
		} else {
			for i := range worlds {
				s.DrawEffect(mesh, texture, worlds[i], colors[i], source, destination)
			}
		}
		// A later ordinary effect must not inherit the per-instance colors.
		following := Identity()
		following[12], following[13] = .4, -.4
		followingColor := [4]float32{.3, .7, .2, .4}
		if singleInBatch {
			s.DrawEffectBatch(mesh, texture, []M4{following}, [][4]float32{followingColor}, 4, 5)
		} else {
			s.DrawEffect(mesh, texture, following, followingColor, 4, 5)
		}
		calls := DrawCalls()
		pixels := make([]byte, 64*64*4)
		gl.ReadPixels(0, 0, 64, 64, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixels[0]))
		return pixels, calls
	}
	for _, blend := range [][2]int32{{4, 5}, {4, 1}, {1, 1}, {2, 0}, {11, 8}, {12, 8}} {
		old, before := draw(false, false, blend[0], blend[1])
		now, after := draw(true, false, blend[0], blend[1])
		if !bytes.Equal(old, now) {
			t.Fatalf("batch changed blended pixels for %v", blend)
		}
		withSingle, calls := draw(true, true, blend[0], blend[1])
		if calls != after || !bytes.Equal(withSingle, now) {
			t.Fatalf("one placement in an effect batch changed blending for %v", blend)
		}
		if before != 4 || after != 2 {
			t.Fatalf("blend %v: draw calls %d -> %d", blend, before, after)
		}
	}
	testMixedEffectBillboards(t, s)
	if code := gl.GetError(); code != gl.NO_ERROR {
		t.Fatalf("GL error %#x", code)
	}
}

func testMixedEffectBillboards(t *testing.T, s *Scene3D) {
	t.Helper()
	meshes := [2]*Mesh{NewMesh(EffectBillboardGeometry(false)), NewMesh(EffectBillboardGeometry(true))}
	defer meshes[0].Delete()
	defer meshes[1].Delete()
	image := img.Texture{RGBA: &img.RGBA{W: 2, H: 2, Pix: []byte{
		255, 30, 50, 255, 30, 255, 50, 255, 50, 30, 255, 255, 255, 255, 50, 255,
	}}}
	textures := [2]*Texture{Upload(image), Upload(image)}
	var geometry EffectGeometryCache
	defer geometry.Delete()
	vertices, _ := EffectBillboardGeometry(false)
	for i := range vertices {
		vertices[i].Pos[1] *= .7
	}
	static := geometry.Geometry(1, vertices, []uint32{2, 3, 0, 1, 2, 0}, 0, nil)
	if static == nil || static.flat == nil {
		t.Fatal("static 3DE quad could not use the compatibility batch")
	}

	defer textures[0].Delete()
	defer textures[1].Delete()

	draw := func(merged, conflictingWrap, withStatic bool) ([]byte, int) {
		gl.Viewport(0, 0, 64, 64)
		gl.DepthMask(true)
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
		s.Begin()
		s.BeginEffects()
		ResetDrawCalls()
		for i, mirror := range []bool{false, true, false} {
			mesh, texture := meshes[0], textures[0]
			if mirror {
				mesh = meshes[1]
				if !conflictingWrap {
					texture = textures[1]
				}
			}
			world := Identity()
			world[12], world[14] = float32(i)*.2-.2, .5
			worlds := []M4{world}
			colors := [][4]float32{{1, .8, .6, .5}}
			if withStatic && i == 1 {
				if merged {
					s.DrawEffectGeometry(static, texture, worlds, colors, nil, 4, 5)
				} else {
					s.DrawVisibleEffectBatch(static.mesh, texture, worlds, colors, 4, 5, false)
				}
				continue
			}
			if merged {
				if !s.QueueEffectBillboard(texture, worlds, colors, 4, 5, mirror) {
					t.Fatal("compatibility billboard fell back")
				}
			} else {
				s.DrawVisibleEffectBatch(mesh, texture, worlds, colors, 4, 5, mirror)
			}
		}
		s.EndEffects()
		pixels := make([]byte, 64*64*4)
		gl.ReadPixels(0, 0, 64, 64, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixels[0]))
		return pixels, DrawCalls()
	}
	for _, conflictingWrap := range []bool{false, true} {
		want, before := draw(false, conflictingWrap, false)
		got, after := draw(true, conflictingWrap, false)
		expected := 1
		if conflictingWrap {
			expected = 3
		}
		if before != 3 || after != expected || !bytes.Equal(want, got) {
			t.Fatalf("billboards with wrap conflict %t: draws %d → %d, expected 3 → %d, pixels equal %t", conflictingWrap, before, after, expected, bytes.Equal(want, got))
		}
	}
	want, before := draw(false, false, true)
	got, after := draw(true, false, true)
	if before != 3 || after != 1 || !bytes.Equal(want, got) {
		t.Fatalf("mixed 3DE and billboards: draws %d → %d, pixels equal %t", before, after, bytes.Equal(want, got))
	}
}
