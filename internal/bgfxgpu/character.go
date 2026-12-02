//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"errors"
	"fmt"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	gximage "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/model"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// ErrNoActorMeshes identifies a missing model in the local asset pack.
var ErrNoActorMeshes = errors.New("no character meshes available")

type characterPart struct {
	mesh          *Mesh       // CPU-posed stream, created on first use by a shadow caster
	skinShared    *sharedSkin // bind pose with bone weights shared by every actor using the file, nil when unsupported
	gpuBones      BonePalette
	indices       []uint32
	source        scene.PortableSkinPart
	texture       *Texture
	vertices      []render.Vertex
	palette       []render.M4
	alphaRef      float32
	cloakShoulder bool
	twoSided      bool
}

type heldPart struct {
	shield   bool
	mesh     *Mesh
	texture  *Texture
	bindings []scene.ItemAttachment
	cutout   bool
}

type characterEmblem struct {
	pattern [6]uint8
	mesh    *Mesh
	source  *scene.CloakEmblemSource
	layers  [3]*Texture
}

type Character struct {
	HidePrimaryWeapon                  bool
	emblem                             characterEmblem
	HideCloak                          bool
	cloakMesh                          *Mesh
	cloakSource                        *scene.CloakSource
	cloakTexture                       *Texture
	cloakRevision                      uint64
	Pose                               *scene.Character
	parts                              []characterPart
	held                               []heldPart
	textures                           map[string]*Texture
	scale                              render.M4
	world                              render.M4
	inventoryCenter, inventoryDistance float32
	bindMin, bindMax                   render.V3
	device                             *Device
}

func (d *Device) LoadCharacter(assets *scene.Assets, appearance scene.Appearance) (*Character, error) {
	pose, err := scene.NewCharacterPose(assets, appearance)
	if err != nil {
		return nil, err
	}
	return d.BindCharacter(assets, appearance, pose)
}

// BindCharacter uses the animation controller owned by the shared client.
func (d *Device) BindCharacter(assets *scene.Assets, appearance scene.Appearance, pose *scene.Character) (_ *Character, resultErr error) {
	if pose == nil {
		return nil, fmt.Errorf("missing character pose")
	}
	c := &Character{device: d, Pose: pose, textures: d.characterTextureCache(), scale: appearance.ScaleMatrix()}
	defer func() {
		if resultErr != nil {
			c.Close()
		}
	}()
	if err := d.loadCharacterParts(c, assets, assets.CharacterPartFiles(appearance)); err != nil {
		return nil, err
	}
	if appearance.CloakType == 24 || appearance.CloakType == 39 {
		if err := d.loadCloak(c, assets, appearance); err != nil {
			clientlog.Warnf("bgfx cloak model %d: %v", appearance.CloakModel, err)
		}
	}
	var heldGeometry []scene.HeldItemGeometry
	for _, item := range [...]struct {
		typ, index uint8
		shield     bool
	}{
		{appearance.WeaponType, appearance.WeaponModel, false},
		{appearance.ShieldType, appearance.ShieldModel, true},
	} {
		if item.typ == 0 {
			continue
		}
		spec, err := assets.HeldItem(appearance.Prefix(), item.typ, item.index, item.shield)
		if err != nil || len(spec.Indices) == 0 || len(spec.Bindings) == 0 {
			continue
		}
		texture, err := uploadObjectTexture(d, assets.Arc, c.textures, spec.Texture, false)
		if err != nil {
			return nil, err
		}
		mesh, err := d.NewMesh(spec.Vertices, spec.Indices)
		if err != nil {
			return nil, err
		}
		c.held = append(c.held, heldPart{shield: item.shield, mesh: mesh, texture: texture, bindings: spec.Bindings, cutout: spec.Cutout})
		heldGeometry = append(heldGeometry, spec)
	}
	c.bindPoseGeometry(heldGeometry, appearance)
	return c, nil
}

func (d *Device) LoadCreature(assets *scene.Assets, pose *scene.CreatureActor) (*Character, error) {
	body := &Character{device: d, Pose: pose.Character, textures: d.characterTextureCache(), scale: render.Identity()}
	if err := d.loadCharacterParts(body, assets, pose.PartFiles()); err != nil {
		body.Close()
		return nil, err
	}
	body.bindPoseGeometry(nil, scene.Appearance{})
	return body, nil
}

func (c *Character) bindPoseGeometry(held []scene.HeldItemGeometry, appearance scene.Appearance) {
	parts := make([]scene.PortableSkinPart, len(c.parts))
	for i, part := range c.parts {
		parts[i] = part.source
	}
	c.Pose.BindPortableGeometry(parts, held, appearance)
}

func (d *Device) loadCharacterParts(c *Character, assets *scene.Assets, parts []scene.CharacterPartFile) error {
	for axis := range c.bindMin {
		c.bindMin[axis], c.bindMax[axis] = float32(math.Inf(1)), float32(math.Inf(-1))
	}
	for _, spec := range parts {
		if _, err := d.appendCharacterPart(c, assets, spec, false); err != nil {
			return err
		}
	}
	if len(c.parts) == 0 {
		return ErrNoActorMeshes
	}
	return nil
}

func (d *Device) appendCharacterPart(c *Character, assets *scene.Assets, spec scene.CharacterPartFile, cloakShoulder bool) (bool, error) {
	raw, err := assets.Arc.ReadFile(spec.Mesh)
	if err != nil {
		return false, nil
	}
	src, err := model.Parse3DC(raw)
	if err != nil {
		return false, err
	}
	indices := make([]uint32, 0, len(src.Faces)*3)
	for _, face := range src.Faces {
		if int(face[0]) < len(src.Vertices) && int(face[1]) < len(src.Vertices) && int(face[2]) < len(src.Vertices) {
			indices = append(indices, uint32(face[0]), uint32(face[1]), uint32(face[2]))
		}
	}
	if len(indices) == 0 {
		return false, nil
	}
	texture, err := uploadObjectTexture(d, assets.Arc, c.textures, spec.Texture, false)
	if err != nil {
		return false, err
	}
	var skinMesh *sharedSkin
	if bones := len(src.Bones); bones > 0 && bones <= MaxGPUBones {
		var err error
		if skinMesh, err = d.sharedSkinMesh(spec.Mesh, src, indices); err != nil {
			return false, err
		}
	}
	for _, vertex := range src.Vertices {
		for axis, value := range vertex.Pos {
			c.bindMin[axis] = min(c.bindMin[axis], value)
			c.bindMax[axis] = max(c.bindMax[axis], value)
		}
	}
	alpha := float32(-1)
	if spec.Cutout {
		alpha = spec.AlphaRef
		if alpha == 0 {
			alpha = .5
		}
	}
	c.parts = append(c.parts, characterPart{skinShared: skinMesh, indices: indices, source: scene.PortableSkinPart{File: spec.Mesh, Mesh: src, Face: spec.Kind == "face"}, texture: texture, vertices: make([]render.Vertex, len(src.Vertices)), palette: make([]render.M4, len(src.Bones)), alphaRef: alpha, cloakShoulder: cloakShoulder, twoSided: cloakShoulder || spec.Kind == "helmet"})
	return true, nil
}

func (d *Device) loadCloak(c *Character, assets *scene.Assets, appearance scene.Appearance) error {
	src, err := assets.CloakSource(appearance)
	if err != nil {
		return err
	}
	if _, ok := assets.Arc.Lookup(src.Texture); !ok {
		return fmt.Errorf("missing texture %s", src.Texture)
	}
	mesh, err := d.NewAnimatedMesh(src.VertexCount(), src.Indices)
	if err != nil {
		return err
	}
	loaded, err := d.appendCharacterPart(c, assets, scene.CharacterPartFile{Mesh: src.Shoulder, Texture: src.Texture}, true)
	if err != nil || !loaded {
		mesh.Close()
		if err != nil {
			return err
		}
		return fmt.Errorf("missing shoulder geometry %s", src.Shoulder)
	}
	c.cloakMesh, c.cloakTexture = mesh, c.parts[len(c.parts)-1].texture
	c.cloakSource = src
	c.Pose.AttachPortableCloak(src)
	return d.SetCloakEmblem(c, assets, appearance.CloakEmblem)
}

// SetCloakEmblem changes only the decal layers of the equipped cloak.
func (d *Device) SetCloakEmblem(c *Character, assets *scene.Assets, pattern [6]uint8) error {
	if c == nil || c.cloakSource == nil || c.emblem.pattern == pattern {
		return nil
	}
	source := assets.CloakEmblemSource(pattern, c.cloakSource)
	overlay := characterEmblem{pattern: pattern, source: source, mesh: c.emblem.mesh}
	if source == nil {
		c.emblem = overlay
		return nil
	}
	for i, layer := range source.Layers {
		if layer.Texture == "" {
			continue
		}
		texture := c.textures[layer.Texture]
		if texture == nil {
			raw, err := assets.Arc.ReadFile(layer.Texture)
			if err != nil {
				continue
			}
			pixels, err := gximage.DecodeResource(layer.Texture, raw)
			if err != nil {
				clientlog.Warnf("bgfx emblem %s: %v", layer.Texture, err)
				continue
			}
			texture, err = d.UploadTexture(pixels)
			if err != nil {
				return err
			}
			c.textures[layer.Texture] = texture
		}
		overlay.layers[i] = texture
	}
	if overlay.layers != ([3]*Texture{}) && overlay.mesh == nil {
		indices := scene.CloakEmblemIndices()
		mesh, err := d.NewAnimatedMesh(9, indices[:])
		if err != nil {
			return err
		}
		overlay.mesh = mesh
	}
	// The next draw refreshes the patch even if the crowd reused the cloth.
	c.cloakRevision = 0
	c.emblem = overlay
	return nil
}

// CrowdClothPose returns the pose of a nearby visible cape for cloth preparation.
func (c *Character) CrowdClothPose(matrix render.M4, frustum render.Frustum) *scene.Character {
	if c.cloakMesh == nil || c.HideCloak || c.Pose.Concealed || c.Pose.CorpseFade >= 1 {
		return nil
	}
	world := c.scale.Mul(matrix)
	center := transformSkinVector(c.bindMin.Add(c.bindMax).Scale(.5), world, 1)
	// Allow for animation and the cloak extending beyond the bind-pose body.
	radius := c.bindMax.Sub(c.bindMin).Len() * max(
		render.V3{world[0], world[1], world[2]}.Len(),
		render.V3{world[4], world[5], world[6]}.Len(),
		render.V3{world[8], world[9], world[10]}.Len(),
	)
	if !frustum.SphereVisible(center, radius) {
		return nil
	}
	c.Pose.World = world
	return c.Pose
}

func (c *Character) drawCloak(pass *StaticModels, bones []render.M4) error {
	cloth, revision := c.Pose.PortableCloakVertices(c.world, bones)
	if revision != c.cloakRevision {
		if err := c.cloakMesh.UpdateVertices(cloth); err != nil {
			return err
		}
		if c.emblem.layers != ([3]*Texture{}) {
			patch := c.emblem.source.Vertices(cloth)
			if err := c.emblem.mesh.UpdateVertices(patch[:]); err != nil {
				return err
			}
		}
		c.cloakRevision = revision
	}
	fade := c.Pose.CorpseFade
	if err := pass.Draw(c.cloakMesh, StaticMaterial{Texture: c.cloakTexture, AlphaRef: .5, Unlit: true, CorpseFade: fade}, c.world); err != nil {
		return err
	}
	for i, texture := range c.emblem.layers {
		if texture != nil {
			material := StaticMaterial{Texture: texture, AlphaRef: -1, Unlit: true, NoFog: true, Blend: true, Clamp: true, CorpseFade: fade}
			pass.draw(c.emblem.mesh, material, c.world, c.emblem.source.Layers[i].Tint, 0, nil, nil)
		}
	}
	return nil
}

// packBones stores each matrix as the three columns the skin shader dots with
// (x, y, z, 1) positions and (x, y, z, 0) normals.
func packBones(dst []float32, palette []render.M4) []float32 {
	for _, m := range palette {
		dst = append(dst,
			m[0], m[4], m[8], m[12],
			m[1], m[5], m[9], m[13],
			m[2], m[6], m[10], m[14])
	}
	return dst
}

func transformSkinVector(v [3]float32, m render.M4, w float32) render.V3 {
	return render.V3{
		v[0]*m[0] + v[1]*m[4] + v[2]*m[8] + w*m[12],
		v[0]*m[1] + v[1]*m[5] + v[2]*m[9] + w*m[13],
		v[0]*m[2] + v[1]*m[6] + v[2]*m[10] + w*m[14],
	}
}

func (c *Character) inventoryFrame(fov, heightScale float32) (float32, float32) {
	if c.inventoryDistance > 0 {
		return c.inventoryCenter, c.inventoryDistance
	}
	lo, hi := c.bindMin[1], c.bindMax[1]
	if lo >= hi {
		return 1, 3
	}
	c.inventoryCenter, c.inventoryDistance = scene.InventoryFrameForBounds(lo, hi, fov, heightScale)
	return c.inventoryCenter, c.inventoryDistance
}

func (c *Character) PortraitFrame(aspect, fov float32) (float32, float32) {
	if c == nil {
		return 1, 0
	}
	return scene.PortraitFrameForBounds(c.bindMin, c.bindMax, aspect, fov, c.scale[5])
}

func (c *Character) Draw(pass *StaticModels, matrix render.M4) error {
	light := render.V3{-1, -1, -1}
	if pass.portrait {
		light = render.V3{-.513, -1, .858}
	}
	ambient := scene.CharacterAmbient
	if pass.equipment != 0 {
		ambient = 1
	}
	if !pass.portrait {
		matrix = c.scale.Mul(matrix)
	}
	return c.drawLit(pass, matrix, light, ambient)
}

// DrawWorldPose submits the transform already prepared and scaled by App.
func (c *Character) DrawWorldPose(pass *StaticModels, ambient float32) error {
	if c.Pose.Hidden || c.Pose.CorpseFade >= 1 {
		return nil
	}
	if pass.device.actorCulling && !pass.shadowCaster && !c.worldVisible(pass.device) {
		return nil
	}
	return c.drawLit(pass, c.Pose.World, render.V3{-1, -1, -1}, ambient)
}

// SetActorCulling lets world actors outside every active camera skip skinning
// and upload. Previews and tests leave it off.
func (d *Device) SetActorCulling(enabled bool) { d.actorCulling = enabled }

// worldVisible tests a generous bind-pose sphere against the main camera and,
// when the water capture redraws actors, against the reflection camera.
func (c *Character) worldVisible(d *Device) bool {
	world := c.Pose.World
	center := transformSkinVector(c.bindMin.Add(c.bindMax).Scale(.5), world, 1)
	// Margin for animation, weapons and a cloak beyond the bind pose.
	radius := c.bindMax.Sub(c.bindMin).Len() * 1.5 * max(
		render.V3{world[0], world[1], world[2]}.Len(),
		render.V3{world[4], world[5], world[6]}.Len(),
		render.V3{world[8], world[9], world[10]}.Len(),
	)
	if d.worldFrustum.SphereVisible(center, radius) {
		return true
	}
	return d.waterCaptureScheduled && d.reflectionFrustum.SphereVisible(center, radius)
}

// DrawReflection renders the first-person actor only in the active water capture.
func (c *Character) DrawReflection(pass *StaticModels, ambient float32) error {
	if !pass.device.waterCaptureScheduled {
		return nil
	}
	reflection := *pass
	reflection.reflectionOnly = true
	return c.DrawWorldPose(&reflection, ambient)
}

func (c *Character) DrawPreview(pass *StaticModels, matrix render.M4, light render.V3) error {
	if !pass.portrait {
		matrix = c.scale.Mul(matrix)
	}
	return c.drawLit(pass, matrix, light, scene.CharacterAmbient)
}

func (c *Character) drawLit(pass *StaticModels, matrix render.M4, light render.V3, ambient float32) error {
	reflect := pass.device.waterCaptureScheduled && !pass.portrait && pass.equipment == 0 && !pass.translucent
	if reflect || c.Pose.Concealed {
		draw := *pass
		draw.reflectActor = reflect
		if c.Pose.Concealed {
			draw.actorOpacity = c.Pose.ConcealmentOpacity()
		}
		pass = &draw
	}
	c.world = matrix
	finals := c.Pose.BoneMatrices()
	for i := range c.parts {
		p := &c.parts[i]
		if p.cloakShoulder && (c.HideCloak || c.Pose.Concealed) {
			continue
		}
		for j, bind := range p.source.Mesh.Bones {
			final := render.Identity()
			if j < len(finals) {
				final = finals[j]
			}
			p.palette[j] = render.M4(bind).MulAffine(final)
		}
		if p.skinShared != nil && !pass.shadowCaster && pass.skinProgram.idx != invalidHandle {
			// The shader reproduces the loop below from the same palette.
			p.gpuBones.Data = packBones(p.gpuBones.Data[:0], p.palette)
			material := StaticMaterial{Texture: p.texture, AlphaRef: p.alphaRef, CorpseFade: c.Pose.CorpseFade, Unlit: p.cloakShoulder, CullBack: !p.twoSided,
				LightDir: light, Ambient: ambient, Bones: &p.gpuBones}
			if err := pass.Draw(p.skinShared.mesh, material, c.world); err != nil {
				return err
			}
			continue
		}
		if p.mesh == nil {
			mesh, err := c.device.NewAnimatedMesh(len(p.source.Mesh.Vertices), p.indices)
			if err != nil {
				return err
			}
			p.mesh = mesh
		}
		for j, v := range p.source.Mesh.Vertices {
			pos, normal := render.V3(v.Pos), render.V3(v.Normal)
			if len(p.palette) != 0 {
				pos, normal = render.V3{}, render.V3{}
				weights := [3]float32{v.Weight, v.SecondWeight, v.ThirdWeight}
				for k, weight := range weights {
					if weight <= 0 {
						continue
					}
					m := p.palette[min(int(v.Bones[k]), len(p.palette)-1)]
					pos = pos.Add(transformSkinVector(v.Pos, m, 1).Scale(weight))
					normal = normal.Add(transformSkinVector(v.Normal, m, 0).Scale(weight))
				}
			}
			p.vertices[j] = render.Vertex{Pos: pos, Normal: normal, UV: v.UV}
		}
		if err := p.mesh.UpdateVertices(p.vertices); err != nil {
			return err
		}
		if err := pass.Draw(p.mesh, StaticMaterial{Texture: p.texture, AlphaRef: p.alphaRef, CorpseFade: c.Pose.CorpseFade, Unlit: p.cloakShoulder, CullBack: !p.twoSided,
			LightDir: light, Ambient: ambient}, c.world); err != nil {
			return err
		}
	}
	actor := c.world
	for _, item := range c.held {
		if c.Pose.Mounted || (c.HidePrimaryWeapon || c.Pose.ThrownWeaponHidden()) && !item.shield {
			continue
		}
		alpha := float32(-1)
		if item.cutout {
			alpha = .5
		}
		// Rigid equipment uses scene lighting. The stronger character fill
		// is used by the skinned body.
		material := StaticMaterial{Texture: item.texture, AlphaRef: alpha, CullBack: true, CorpseFade: c.Pose.CorpseFade, LightDir: light, Ambient: 128.0 / 255}
		for _, binding := range item.bindings {
			if binding.Bone < 0 || binding.Bone >= len(finals) {
				continue
			}
			world := binding.Extra.Mul(finals[binding.Bone]).Mul(actor)
			if err := pass.Draw(item.mesh, material, world); err != nil {
				return err
			}
		}
	}
	if c.cloakMesh != nil && !c.HideCloak && !c.Pose.Concealed {
		return c.drawCloak(pass, finals)
	}
	return nil
}

func (c *Character) PrimaryWeaponMatrix(world render.M4) (render.M4, bool) {
	if c == nil {
		return render.M4{}, false
	}
	for _, part := range c.held {
		if part.shield {
			continue
		}
		b := part.bindings[0]
		bones := c.Pose.BoneMatrices()
		if b.Bone >= 0 && b.Bone < len(bones) {
			return b.Extra.Mul(bones[b.Bone]).Mul(c.scale).Mul(world), true
		}
		return render.M4{}, false
	}
	return render.M4{}, false
}

// DrawnBounds computes a box from the posed vertices of the last submission.
func (c *Character) DrawnBounds() (lo, hi render.V3) {
	for axis := range 3 {
		lo[axis], hi[axis] = math.MaxFloat32, -math.MaxFloat32
	}
	for i := range c.parts {
		for _, vertex := range c.parts[i].vertices {
			p := transformSkinVector(vertex.Pos, c.world, 1)
			for axis := range 3 {
				lo[axis], hi[axis] = min(lo[axis], p[axis]), max(hi[axis], p[axis])
			}
		}
	}
	return
}

func (c *Character) Close() {
	if c == nil {
		return
	}
	c.cloakMesh.Close()
	c.emblem.mesh.Close()
	for _, part := range c.parts {
		part.mesh.Close()
		c.device.releaseSkinMesh(part.skinShared)
	}
	for _, item := range c.held {
		item.mesh.Close()
	}
	c.held = nil
	// Textures are shared across actors and live as long as the device.
	c.parts = nil
}

// characterTextureCache is shared by every actor; bgfx allows only 4096
// textures, which hundreds of players would otherwise exhaust.
func (d *Device) characterTextureCache() map[string]*Texture {
	if d.characterTextures == nil {
		d.characterTextures = make(map[string]*Texture)
	}
	return d.characterTextures
}

// sharedSkin is one bind-pose mesh with bone weights, shared by file.
type sharedSkin struct {
	key  string
	mesh *Mesh
	refs int
}

func (d *Device) sharedSkinMesh(key string, src *model.Mesh3DC, indices []uint32) (*sharedSkin, error) {
	if shared := d.skinMeshes[key]; shared != nil {
		shared.refs++
		return shared, nil
	}
	bones := len(src.Bones)
	bind := make([]render.Vertex, len(src.Vertices))
	weights := make([]SkinVertex, len(src.Vertices))
	for i, v := range src.Vertices {
		bind[i] = render.Vertex{Pos: v.Pos, Normal: v.Normal, UV: v.UV}
		for k, weight := range [3]float32{v.Weight, v.SecondWeight, v.ThirdWeight} {
			weights[i].Index[k] = float32(min(int(v.Bones[k]), bones-1))
			weights[i].Weight[k] = max(weight, 0)
		}
	}
	mesh, err := d.NewSkinnedMesh(bind, weights, indices)
	if err != nil {
		return nil, err
	}
	if d.skinMeshes == nil {
		d.skinMeshes = make(map[string]*sharedSkin)
	}
	shared := &sharedSkin{key: key, mesh: mesh, refs: 1}
	d.skinMeshes[key] = shared
	return shared, nil
}

func (d *Device) releaseSkinMesh(shared *sharedSkin) {
	if shared == nil {
		return
	}
	if shared.refs--; shared.refs <= 0 {
		shared.mesh.Close()
		delete(d.skinMeshes, shared.key)
	}
}
