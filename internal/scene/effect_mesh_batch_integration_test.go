//go:build integration

package scene

import (
	"bytes"
	"os"
	"runtime"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/effect"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

func TestMeshEffectBatchPreservesFramesAndOrderGL(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL")
	}
	testMeshEffectBatchPreservesFramesAndOrderGL(t, platform.DefaultGraphicsAPI())
}

func TestMeshEffectBatchPreservesFramesAndOrderGL33(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL")
	}
	testMeshEffectBatchPreservesFramesAndOrderGL(t, platform.GL33)
}

func testMeshEffectBatchPreservesFramesAndOrderGL(t *testing.T, api platform.GraphicsAPI) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := platform.Open(platform.Config{GraphicsAPI: api, Title: "3DE batch", Width: 64, Height: 64, Hidden: true})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	if err := render.InitWithOptions(render.InitOptions{Compatibility: api == platform.GL33}); err != nil {
		t.Fatal(err)
	}
	s, err := render.NewScene3D()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Delete()
	s.View, s.Proj = render.Identity(), render.Identity()
	texture := render.Upload(img.Texture{RGBA: &img.RGBA{W: 2, H: 1, Pix: []byte{255, 255, 255, 255, 96, 224, 128, 200}}})
	defer texture.Delete()
	points := [][3]float32{{-1, -1, 0}, {1, -1, 0}, {0, 1, 0}}
	mesh := &effect.Mesh3DE{MaxKeyframe: 10, Indices: []uint16{0, 1, 2}}
	for _, p := range points {
		mesh.Vertices = append(mesh.Vertices, effect.MeshVertex{Position: p})
	}
	for _, key := range []int32{0, 10} {
		frame := effect.MeshFrame{Key: key}
		for _, p := range points {
			p[0] += float32(key) / 20
			frame.Vertices = append(frame.Vertices, effect.FrameVertex{Position: p, UV: [2]float32{(p[0] + 1) / 2, .25}})
		}
		mesh.Frames = append(mesh.Frames, frame)
	}
	geometry := newEffectGeometry(mesh)
	definition := &effect.Emitter{BaseAxis: 3, DstBlend: 4, SrcBlend: 5, Colors: []effect.ColorFrame{{RGBA: [4]float32{1, .5, .2, .5}}}}
	particles := []effectParticle{{frame: 0, pos: render.V3{-.2, 0, .5}, life: 1}, {frame: 0, pos: render.V3{0, 0, .5}, life: 1}, {frame: 5, pos: render.V3{.2, 0, .5}, life: 1}, {frame: 5, pos: render.V3{0, .2, .5}, life: 1}, {frame: 0, pos: render.V3{0, -.2, .5}, life: 1}}
	x := &Effect{emitters: []effectEmitter{{definition: definition, geometry: geometry, textures: []*render.Texture{texture}, particles: particles}}, basis: render.Identity()}
	draw := func(batched bool) ([]byte, int) {
		gl.Viewport(0, 0, 64, 64)
		gl.DepthMask(true)
		gl.ClearColor(.1, .1, .1, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
		render.ResetDrawCalls()
		if batched {
			x.Draw(s)
		} else {
			s.Begin()
			for _, particle := range particles {
				m := render.Identity()
				m[0], m[5], m[10] = .3, .3, .3
				m[12], m[13], m[14] = particle.pos[0], particle.pos[1], particle.pos[2]
				s.DrawEffectMesh(geometry.verticesAt(particle.frame), geometry.indices, texture, m, [4]float32{1, 127.0 / 255, 51.0 / 255, 127.0 / 255}, 4, 5)
			}
			s.End()
		}
		calls := render.DrawCalls()
		pixels := make([]byte, 64*64*4)
		gl.ReadPixels(0, 0, 64, 64, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixels[0]))
		return pixels, calls
	}
	before, n := draw(false)
	after, m := draw(true)
	if !bytes.Equal(before, after) {
		t.Fatal("animated mesh batch changed pixels or draw order")
	}
	if n != 5 || m != 3 {
		t.Fatalf("calls = %d -> %d, expected 5 -> 3", n, m)
	}
	// Mixing instanced and single-particle effects in one pass must preserve
	// transparency order, clip state and the transition back to a normal draw.
	following := render.NewMesh([]render.Vertex{{Pos: render.V3{-.1, -.1, .1}}, {Pos: render.V3{.1, -.1, .1}}, {Pos: render.V3{0, .1, .1}}}, []uint32{0, 1, 2})
	defer following.Delete()
	var frames render.EffectGeometryCache
	defer frames.Delete()
	mixed := *definition
	mixed.SrcBlend = 1
	mixed.Colors = []effect.ColorFrame{{RGBA: [4]float32{.2, .6, 1, .3}}}
	effects := make([]*Effect, 24)
	for i := range effects {
		e := x.emitters[0]
		if i%2 != 0 {
			e.definition, e.particles = &mixed, particles[:1]
		}
		effects[i] = &Effect{emitters: []effectEmitter{e}, basis: render.Identity()}
	}
	drawPass := func(grouped bool) ([]byte, int) {
		gl.DepthMask(true)
		gl.ClearColor(.1, .1, .1, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
		render.ResetDrawCalls()
		for _, fx := range effects {
			fx.geometryCache = nil
			if grouped {
				fx.geometryCache = &frames
			}
		}
		if grouped {
			DrawEffects(s, effects)
		} else {
			for _, fx := range effects {
				fx.Draw(s)
			}
		}
		calls := render.DrawCalls()
		s.Begin()
		s.DrawSolid(following, [4]float32{1, 1, 1, 1})
		s.End()
		pixels := make([]byte, 64*64*4)
		gl.ReadPixels(0, 0, 64, 64, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixels[0]))
		return pixels, calls
	}
	for _, plane := range [][4]float32{{}, {0, 1, 0, 0}} {
		s.ClipPlane = plane
		before, n := drawPass(false)
		after, m := drawPass(true)
		if m >= n || !bytes.Equal(before, after) {
			t.Fatalf("shared effect pass changed pixels: clip=%v", plane)
		}
	}
	if code := gl.GetError(); code != gl.NO_ERROR {
		t.Fatalf("GL error %#x", code)
	}
}
