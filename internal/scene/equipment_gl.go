package scene

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

func (c *Character) drawAttachmentsGL(s *render.Scene3D, finals []render.M4) {
	if len(c.attachments) == 0 {
		return
	}
	s.Begin()
	for i, a := range c.attachments {
		if i == 0 && c.hiddenWeaponAction != 0 && c.hiddenWeaponAction == c.ActionID() {
			continue
		}
		if a.bone < 0 || a.bone >= len(finals) {
			continue
		}
		matrix := a.extra.Mul(finals[a.bone]).Mul(c.World)
		ref := float32(-1)
		if a.cut {
			ref = 0.5
		}
		if c.Concealed {
			s.DrawModelFaded(a.part.Mesh, a.part.Tex, matrix, ref, c.ConcealmentOpacity())
		} else {
			s.DrawEquipment(a.part.Mesh, a.part.Tex, matrix, ref, a.part.Alpha)
		}
	}
	if c.spirit() {
		return
	}
	for i := range c.attachments {
		a := &c.attachments[i]
		if i == 0 && c.hiddenWeaponAction != 0 && c.hiddenWeaponAction == c.ActionID() {
			continue
		}
		if a.enchant != nil && !a.hideEnchant && a.bone >= 0 && a.bone < len(finals) {
			c.drawWeaponEnchant(s, a, a.extra.Mul(finals[a.bone]).Mul(c.World))
		}
		if a.glow != nil && !a.hideGlow && a.bone >= 0 && a.bone < len(finals) && !s.Shadow && !s.HideWeaponEffects {
			c.updateWeaponGlow(a, a.extra.Mul(finals[a.bone]).Mul(c.World))
			a.glow.Draw(s)
		}
	}
	if !s.UsesDX11() && !s.UsesVulkan() {
		gl.DepthMask(true)
		gl.Disable(gl.BLEND)
	}
}
