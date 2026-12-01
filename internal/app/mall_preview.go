package app

import (
	"log"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// mountItemType is the equipment type of mounts (vehicle slot 13); the item
// Range byte is the vehicle MON record, as the server's 0x0B01 model.
const mountItemType = 42

type mallPreview struct {
	loaded       bool
	appearance   scene.Appearance
	mount        int // -1 unless previewing a mount
	petModel     int // -1 unless previewing a pet
	race         uint8
	actor        *scene.Character
	vehicle      *scene.Vehicle
	pet          *scene.CreatureActor
	petLo, petHi render.V3
	petFramed    bool
}

// mallPreviewTarget returns the appearance wearing the selected product's
// equipment, or the model selector of a standalone mount or pet.
func (a *App) mallPreviewTarget(base scene.Appearance) (ap scene.Appearance, mount, pet int) {
	products := a.mall.products[a.mallUI.Category]
	index := a.mallUI.Selected
	if index < 0 || index >= len(products) {
		if a.mallUI.Category != ui.MallCategories-1 || len(products) == 0 {
			return base, -1, -1
		}
		index = 0 // Preview the first pet without selecting it for purchase.
	}
	ap = base
	for _, id := range products[index].ItemIDs {
		typ, typeID := uint8(id/1000), uint8(id%1000)
		def := a.itemsItem(typ, typeID)
		if def == nil {
			continue
		}
		if typ == mountItemType {
			return base, int(def.Range), -1
		}
		if typ == proto.PetType {
			return base, -1, int(def.Model)
		}
		slots := inventoryEquipSlots(typ)
		if len(slots) == 0 {
			continue
		}
		model := def.Model
		switch slots[0] {
		case 0:
			ap.Helmet, ap.ShowHelmet = int(model), true
		case 1:
			ap.Upper = model
		case 2:
			ap.Lower = model
		case 3:
			ap.Hand = model
		case 4:
			ap.Foot = model
		case 5:
			ap.WeaponType, ap.WeaponModel, ap.WeaponEnchant = typ, model, 0
			ap.WeaponSkinActive, ap.WeaponSkinModel = false, 0
		case 6:
			ap.ShieldType, ap.ShieldModel, ap.OffhandEnchant = typ, model, 0
		case 7:
			ap.CloakType, ap.CloakModel = typ, model
		case proto.WeaponSkinSlot:
			ap.WeaponSkinActive, ap.WeaponSkinModel = false, 0
			a.assets.ApplyWeaponSkin(&ap, uint16(model))
			if !ap.WeaponSkinActive {
				// Show a compatible reference weapon when the player has no
				// supported weapon equipped. Prefer the original dagger family.
				for _, typ := range [...]uint8{10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15} {
					try := ap
					try.WeaponType, try.WeaponModel, try.WeaponEnchant = typ, 0, 0
					a.assets.ApplyWeaponSkin(&try, uint16(model))
					if try.WeaponSkinActive {
						ap = try
						break
					}
				}
			}
		case proto.CostumeSlot:
			ap.CostumeActive, ap.CostumeParts = false, [5]uint16{}
			a.assets.ApplyCostume(&ap, uint16(model))
		}
	}
	return ap, -1, -1
}

func (a *App) drawMallPreview(w, h int) {
	slot, ok := a.selfSlot()
	if !ok || a.assets == nil || a.mallUI.GiftOpen {
		return
	}
	base := a.appearance(&slot)
	ap, mount, pet := a.mallPreviewTarget(base)
	p := &a.mall.preview
	if !p.loaded || p.appearance != ap || p.mount != mount || p.petModel != pet || p.race != slot.Race {
		*p = mallPreview{loaded: true, appearance: ap, mount: mount, petModel: pet, race: slot.Race}
		var err error
		if mount >= 0 {
			if p.vehicle, err = a.assets.BuildVehicle(slot.Race, uint8(mount)); err != nil {
				log.Printf("mall preview mount: %v", err)
			}
		} else if pet >= 0 {
			p.pet = a.assets.BuildPet(uint8(pet))
			if p.pet != nil {
				// Flying pets rise above their bind pose. Frame the animated
				// pose once to keep the camera steady while the idle clip runs.
				p.pet.World = render.Identity()
				p.petLo, p.petHi, p.petFramed = p.pet.WorldBounds()
				if !p.petFramed {
					p.petLo, p.petHi, p.petFramed = p.pet.PreviewBounds()
				}
			}
		} else if p.actor, err = scene.BuildCharacter(a.assets, ap, "000_normal"); err != nil {
			log.Printf("mall preview: %v", err)
			// A model missing for this race or gender keeps the current look.
			p.actor, _ = scene.BuildCharacter(a.assets, base, "000_normal")
		}
	}
	x, y := a.mallUI.Origin(w, h)
	px, py, pw, ph := ui.MallPreviewRect()
	switch {
	case p.vehicle != nil:
		if lo, hi, ok := p.vehicle.PreviewBounds(); ok {
			a.drawMallCompanion(p.vehicle.Character, p.vehicle.Update, lo, hi, 1, x+px, y+py, pw, ph, w, h)
		}
	case p.petFramed:
		a.drawMallCompanion(p.pet.Character, p.pet.Update, p.petLo, p.petHi, p.pet.Definition.VisualScale(), x+px, y+py, pw, ph, w, h)
	case p.actor != nil:
		// Inventory framing pulled back a little, so equipped weapons show.
		pullback := float32(1.2)
		if ap.WeaponSkinActive {
			pullback = 1.6
		}
		a.drawTurnedActor(p.actor, ap, x+px, y+py, pw, ph, w, h, a.mallUI.PreviewYaw, pullback)
	}
}

// drawMallCompanion frames a standalone animated model.
func (a *App) drawMallCompanion(v *scene.Character, update func(float32), lo, hi render.V3, scale float32, x, y, width, height, w, h int) {
	lo, hi = lo.Scale(scale), hi.Scale(scale)
	const fov = 34 * math.Pi / 180
	center := lo.Add(hi).Scale(.5)
	size := hi.Sub(lo)
	// Fit height and the turned body length in their own view angles.
	tanV := math.Tan(fov / 2)
	tanH := tanV * float64(width) / float64(height)
	length := float64(max(size[0], size[2]))
	distance := float32(math.Max(float64(size[1])/2/tanV, length*.45/tanH)+length/2) * .85 // part boxes exceed the posed mesh
	a.sprites.Flush()
	render.InViewport(x, y, width, height, h, func() {
		s := a.actorPreviewScene()
		s.SetCameraView(render.V3{0, center[1], distance}, render.V3{0, center[1], 0}, render.V3{0, 1, 0})
		s.Proj = render.PerspectiveFovLH(fov, float32(width)/float32(height), .01, 100)
		s.FogStart, s.FogEnd = 10000, 20000
		s.LightDir = render.V3{-1, -1, -1}
		s.CharacterAmbient = 1
		s.Begin()
		yaw := float32(-35*math.Pi/180) + a.mallUI.PreviewYaw
		facing := render.V3{float32(math.Sin(float64(yaw))), 0, -float32(math.Cos(float64(yaw)))}
		v.World = render.Basis(render.V3{}, facing, render.V3{0, 1, 0})
		for i := range 12 {
			v.World[i] *= scale
		}
		modelCenter := center.Scale(1 / scale)
		v.World[12] = -modelCenter[0]*v.World[0] - modelCenter[2]*v.World[8]
		v.World[14] = -modelCenter[0]*v.World[2] - modelCenter[2]*v.World[10]
		update(float32(a.frameDT))
		v.Draw(a.skinner, &s)
		s.End()
	})
	a.sprites.Begin(w, h)
}
