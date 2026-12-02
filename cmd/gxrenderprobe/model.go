//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package main

import (
	"fmt"
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/bgfxgpu"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	gximage "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type modelPart struct {
	mesh     *bgfxgpu.Mesh
	texture  *bgfxgpu.Texture
	frames   [][]world.Vertex
	vertices []render.Vertex
}

type probeModel struct {
	parts             []modelPart
	center            render.V3
	radius            float32
	frame, frameCount int
	interval          int32
}

func loadModel(assets *archive.Archive, device *bgfxgpu.Device, file string) (_ *probeModel, retErr error) {
	raw, err := assets.ReadFile(file)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(path.Ext(file), ".vani") {
		return loadAnimatedModel(assets, device, file, raw)
	}
	src, err := world.ParseSMOD(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	model := &probeModel{center: render.V3(src.Center), radius: max(src.Radius, 1)}
	defer func() {
		if retErr != nil {
			model.close()
		}
	}()
	for _, part := range src.Meshes {
		vertices, indices := scene.StaticMeshGeometry(part)
		if len(indices) == 0 {
			continue
		}
		mesh, err := device.NewMesh(vertices, indices)
		if err != nil {
			return nil, err
		}
		model.parts = append(model.parts, modelPart{mesh: mesh})
		name := ""
		if part.Texture != "" {
			name = "Entity/Texture/" + scene.DDSName(path.Base(strings.ReplaceAll(part.Texture, `\`, "/")))
		}
		texture, err := uploadModelTexture(assets, device, name)
		if err != nil {
			return nil, err
		}
		model.parts[len(model.parts)-1].texture = texture
	}
	if len(model.parts) == 0 {
		return nil, fmt.Errorf("%s has no drawable triangles", file)
	}
	return model, nil
}

func loadAnimatedModel(assets *archive.Archive, device *bgfxgpu.Device, file string, raw []byte) (_ *probeModel, retErr error) {
	src, err := world.ParseVANI(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	model := &probeModel{center: render.V3(src.Center), radius: max(src.Radius, 1), frame: -1,
		frameCount: src.FrameCount, interval: src.FrameMilliseconds}
	defer func() {
		if retErr != nil {
			model.close()
		}
	}()
	resolver := scene.NewAssets(assets)
	for _, part := range src.Meshes {
		if len(part.Faces) == 0 {
			continue
		}
		indices := scene.VANIMeshIndices(part.Faces)
		mesh, err := device.NewAnimatedMesh(len(part.Frames[0]), indices)
		if err != nil {
			return nil, err
		}
		model.parts = append(model.parts, modelPart{mesh: mesh, frames: part.Frames,
			vertices: make([]render.Vertex, len(part.Frames[0]))})
		name, _ := resolver.FindTextureFile(part.Texture)
		texture, err := uploadModelTexture(assets, device, name)
		if err != nil {
			return nil, err
		}
		model.parts[len(model.parts)-1].texture = texture
	}
	if len(model.parts) == 0 {
		return nil, fmt.Errorf("%s has no drawable triangles", file)
	}
	return model, nil
}

func uploadModelTexture(assets *archive.Archive, device *bgfxgpu.Device, file string) (*bgfxgpu.Texture, error) {
	decoded := gximage.Texture{RGBA: &gximage.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 255}}}
	if file != "" {
		raw, err := assets.ReadFile(file)
		if err != nil {
			return nil, err
		}
		decoded, err = gximage.DecodeResource(file, raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}
	return device.UploadTexture(decoded)
}

func (m *probeModel) close() {
	for _, part := range m.parts {
		part.texture.Close()
		part.mesh.Close()
	}
}

func (m *probeModel) draw(device *bgfxgpu.Device, pass *bgfxgpu.StaticModels, w, h int, elapsed float64) error {
	if m.frameCount != 0 {
		frame := scene.VANIFrame(elapsed, m.frameCount, m.interval)
		if frame != m.frame {
			for _, part := range m.parts {
				scene.FillVANIVertices(part.vertices, part.frames[frame])
				if err := part.mesh.UpdateVertices(part.vertices); err != nil {
					return err
				}
			}
			m.frame = frame
		}
	}
	eye := m.center.Add(render.V3{1.1 * m.radius, .8 * m.radius, -2.7 * m.radius})
	view := render.LookAtLH(eye, m.center, render.V3{0, 1, 0})
	projection := render.PerspectiveFovLH(.85, float32(w)/float32(h), .05*m.radius, 8*m.radius)
	device.SetWorldCamera(view, projection)
	for _, part := range m.parts {
		material := bgfxgpu.StaticMaterial{Texture: part.texture, AlphaRef: render.NativeWorldAlphaRef(false),
			LightDir: render.V3{.4, -1, .5}, Ambient: .45}
		if err := pass.Draw(part.mesh, material, render.Identity()); err != nil {
			return err
		}
	}
	return nil
}
