package scene

import (
	"fmt"
	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/effect"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// EffectPacket is valid for the duration of its submission callback. Geometry
// with ID zero is a stock billboard. MirrorUV selects its mirrored variant.
type EffectPacket struct {
	GeometryID          uint64
	Vertices            []render.Vertex
	Indices             []uint32
	World               render.M4
	Color               [4]float32
	Texture             *render.Texture
	Source, Destination int32
	Clamp, MirrorUV     bool
	Animated            bool
}

// SubmitPortable uses the same ordered simulation output as the OpenGL pass.
func (x *Effect) SubmitPortable(view render.M4, submit func(EffectPacket) error) error {
	x.prepareDraw(view, nil, nil)
	for _, draw := range x.draws {
		for i := draw.start; i < draw.end; i++ {
			packet := EffectPacket{World: x.batchWorld[i], Color: x.batchColor[i], Texture: draw.texture,
				Source: draw.source, Destination: draw.destination, Clamp: draw.clamp, MirrorUV: draw.clamp}
			if g := draw.geometry; g != nil {
				// The GL 3DE pass repeats authored UVs. Unk29 controls only
				// the stock billboard's sampler and mirrored geometry.
				packet.Clamp, packet.MirrorUV = false, false
				packet.GeometryID = g.id
				packet.Animated = len(g.source.Frames) > 1
				packet.Vertices = g.verticesAt(x.batchFrames[draw.poses+i-draw.start])
				packet.Indices = g.indices
			}
			if err := submit(packet); err != nil {
				return err
			}
		}
	}
	return nil
}

type portableEffectPlacement struct {
	world    render.M4
	sequence int
	radius   float32
	active   *Effect
}

type PortableMapEffects struct {
	assets     *Assets
	library    *effect.Library
	file       string
	placements []portableEffectPlacement
	failed     map[int]bool
}

// NewPortableEffectAssets uses renderer-owned textures for all EFT loads.
func NewPortableEffectAssets(arc *archive.Archive, texture func(file string, world bool) *render.Texture) *Assets {
	a := NewAssets(arc)
	a.effectTexture = texture
	return a
}

// LoadPortableMapEffects prepares the CPU simulation using renderer-owned textures.
func LoadPortableMapEffects(arc *archive.Archive, definition *world.WLD, texture func(file string, world bool) *render.Texture) (*PortableMapEffects, error) {
	if texture == nil {
		return nil, fmt.Errorf("portable effects require a texture uploader")
	}
	a := NewPortableEffectAssets(arc, texture)
	p := &PortableMapEffects{assets: a, failed: map[int]bool{}}
	if len(definition.Effects) == 0 || definition.EffectFile == "" {
		return p, nil
	}
	file := mapEffectPath(definition.EffectFile)
	lib, err := a.worldEffectLibrary(file)
	if err != nil {
		return nil, err
	}
	p.file, p.library = file, lib
	bounds := effectSequenceBounds(a, lib, definition.Effects)
	for _, entry := range definition.Effects {
		if i := int(entry.Effect); i >= 0 && i < len(lib.Sequences) {
			position := render.V3(entry.Pos)
			matrix := render.Basis(position, render.V3(entry.Fwd), render.V3(entry.Up))
			p.placements = append(p.placements, portableEffectPlacement{world: matrix, sequence: i, radius: bounds[entry.Effect]})
		}
	}
	return p, nil
}

// Prepare advances each effect once and retains instances visible to either camera.
func (p *PortableMapEffects) Prepare(dt float32, cameras ...EffectCamera) {
	type camera struct {
		eye     render.V3
		frustum render.Frustum
		reach   float32
		valid   bool
	}
	var local [2]camera
	visibleFrom := local[:0]
	for _, c := range cameras {
		reach, valid := mapEffectCameraReach(c.Projection)
		visibleFrom = append(visibleFrom, camera{c.Eye, render.ViewFrustum(c.View, c.Projection), reach, valid})
	}
	for i := range p.placements {
		instance := &p.placements[i]
		position := render.V3{instance.world[12], instance.world[13], instance.world[14]}
		resident, visible := false, false
		for _, c := range visibleFrom {
			offset := position.Sub(c.eye)
			if mapEffectWithinReach(c.reach, c.valid, offset.Dot(offset), instance.radius) {
				resident = true
				if c.frustum.SphereVisible(position, instance.radius) {
					visible = true
					break
				}
			}
		}
		if !resident {
			instance.active = nil
			continue
		}
		if instance.active == nil && visible && !p.failed[instance.sequence] {
			next, err := loadEffectLibrary(p.assets, p.file, instance.sequence, p.library)
			if err != nil {
				p.failed[instance.sequence] = true
				clientlog.Warnf("%s sequence %d: %v", p.file, instance.sequence, err)
				continue
			}
			next.SetTransform(instance.world)
			instance.active = next
		}
		if instance.active != nil {
			instance.active.Update(dt)
		}
	}
}

// Submit draws an already prepared effect set using the receiving camera.
func (p *PortableMapEffects) Submit(c EffectCamera, submit func(EffectPacket) error) error {
	frustum := render.ViewFrustum(c.View, c.Projection)
	reach, valid := mapEffectCameraReach(c.Projection)
	for i := range p.placements {
		instance := &p.placements[i]
		if instance.active == nil {
			continue
		}
		position := render.V3{instance.world[12], instance.world[13], instance.world[14]}
		offset := position.Sub(c.Eye)
		if mapEffectWithinReach(reach, valid, offset.Dot(offset), instance.radius) && frustum.SphereVisible(position, instance.radius) {
			if err := instance.active.SubmitPortable(c.View, submit); err != nil {
				return err
			}
		}
	}
	return nil
}

func (p *PortableMapEffects) Draw(view, projection render.M4, eye render.V3, dt float32, submit func(EffectPacket) error) error {
	camera := EffectCamera{eye, view, projection}
	p.Prepare(dt, camera)
	return p.Submit(camera, submit)
}
