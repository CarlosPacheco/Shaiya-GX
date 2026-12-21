package vulkan

import (
	"image"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
)

// The DirectX 11 renderer executes the same recorded frames as Vulkan. Frame
// recording is API-neutral; everything that touches a graphics API goes
// through these interfaces when it is selected. See dx11_windows.go.
type dxBackend interface {
	newTexture(source img.Texture) (*SpriteTexture, error)
	newTerrainBits(side uint32, blocks []byte) (*SpriteTexture, error)
	closeTexture(t *SpriteTexture)
	newMesh(vertices []byte, indices []uint32, stride int, skinned bool) (*Mesh, error)
	rewriteMesh(m *Mesh, vertices []byte) error
	closeMesh(m *Mesh)
	newFrame(width, height uint32, writeAlpha bool, samples int) (*Frame, error)
	closeFrame(f *Frame)
	setSceneSize(f *Frame, width, height int) error
	sampleCounts() []int
	setSamples(f *Frame, samples int) error
	newSceneColor(f *Frame) (*SpriteTexture, error)
	requestDepth(f *Frame) error
	hoverDepth(f *Frame, column, row int) (float32, bool)
	depthAt(f *Frame, x, y int) (float32, bool)
	render(f *Frame, clear [4]float32) error
	capture(f *Frame) (*image.NRGBA, error)
	sampledTarget(f *Frame) *SpriteTexture
	close()
}

type dxPresenter interface {
	present(frame *Frame, width, height int, clear [4]float32, capture bool) (bool, *image.NRGBA, error)
	setVSync(on bool)
	close()
}

// frameClear records the clear color a capture renders with.
func frameClear(f *Frame, clear [4]float32) *Frame {
	if f.background == nil {
		f.background = &clear
	}
	return f
}

// DirectX reports that DirectX 11 executes this device's frames.
func (d *Device) DirectX() bool { return d.dx != nil }
