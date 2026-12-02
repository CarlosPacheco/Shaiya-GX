package scene

import (
	"fmt"
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/effect"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type creatureBoneEffect struct {
	bone, index int
	attempted   bool
	instance    *Effect
}

func (a *Assets) monsterEmitter(index int) (*Effect, error) {
	if !a.monsterEffectTried {
		a.monsterEffectTried = true
		raw, err := a.Arc.ReadFile("Effect/Monster.EFT")
		if err != nil {
			raw, err = a.Arc.ReadFile("Monster/Monster.EFT")
		}
		if err != nil {
			return nil, err
		}
		a.monsterEffectLibrary, err = effect.ParseEFT(raw)
		if err != nil {
			return nil, err
		}
	}
	l := a.monsterEffectLibrary
	if l == nil || index < 0 || index >= len(l.Effects) {
		return nil, fmt.Errorf("monster emitter %d unavailable", index)
	}
	single := *l
	single.Sequences = []effect.Sequence{{Records: []effect.Record{{Effect: int32(index)}}}}
	return loadEffectLibrary(a, fmt.Sprintf("Effect/Monster.EFT#emitter%d", index), 0, &single)
}

func (m *CreatureActor) queueModelEffect(action int) {
	slot := action - 2
	if action == 5 {
		slot = 3
	}
	if slot < 0 || slot >= len(m.visual.Effects) {
		return
	}
	name := m.visual.Effects[slot]
	if strings.EqualFold(path.Ext(name), ".eft") && len(m.pendingEffects) < 4 {
		m.pendingEffects = append(m.pendingEffects, path.Base(strings.ReplaceAll(name, `\`, "/")))
	}
}

// Prepare once per frame, independently of main/reflection draw passes. Two
// uncached emitter creations per frame bound crowded-area preparation work.
func (m *CreatureActor) PrepareEffects(dt float32, enabled, alive bool, budget *int) {
	if m == nil {
		return
	}
	// Native 00432890 creates MON attachments with the actor. 0044f2f0 /
	// 00432bc0 use actor/frustum visibility, not a separate 50/55-unit radius.
	if !enabled {
		m.boneEffects = nil
		m.boneEffectsReady = false
		m.attackEffects = nil
		m.pendingEffects = nil
		return
	}
	if !m.boneEffectsReady {
		for _, pair := range m.visual.BoneEffects {
			if pair[0] >= 0 && pair[1] >= 0 {
				m.boneEffects = append(m.boneEffects, creatureBoneEffect{bone: int(pair[0]), index: int(pair[1])})
			}
		}
		m.boneEffectsReady = true
	}
	poses := m.finals()
	for i := range m.boneEffects {
		e := &m.boneEffects[i]
		if e.bone >= len(poses) {
			continue
		}
		if e.instance == nil && !e.attempted && alive && *budget > 0 {
			*budget--
			e.attempted = true
			var err error
			e.instance, err = m.assets.monsterEmitter(e.index)
			if err != nil {
				m.assets.Missing[err.Error()] = true
			} else {
				e.instance.ScaleParticleSizes(m.modelScale())
			}
		}
		if e.instance != nil {
			if !alive {
				e.instance.Stop()
			}
			e.instance.SetBoneTransform(poses[e.bone].Mul(m.World))
			e.instance.Update(dt)
		}
	}
	for len(m.pendingEffects) > 0 && *budget > 0 {
		name := m.pendingEffects[0]
		m.pendingEffects = m.pendingEffects[1:]
		*budget--
		x, err := LoadEffect(m.assets, "Effect/"+name, 0)
		if err != nil {
			m.assets.Missing[err.Error()] = true
			continue
		}
		m.attackEffects = append(m.attackEffects, x)
	}
	kept := m.attackEffects[:0]
	for _, x := range m.attackEffects {
		// Native 0x432bc0 copies the monster's current position and facing
		// into every live action effect each frame, under its visual scale.
		x.SetScaledTransform(creatureEffectWorld(m.World), m.modelScale())
		if m.cueTime <= 0 && m.action != 5 {
			x.Stop()
		}
		x.Update(dt)
		if !x.Done() {
			kept = append(kept, x)
		}
	}
	clear(m.attackEffects[len(kept):])
	m.attackEffects = kept
}

// HasDrawEffects reports whether this actor can issue a transparent draw.
func (m *CreatureActor) HasDrawEffects() bool {
	if len(m.attackEffects) != 0 {
		return true
	}
	for _, effect := range m.boneEffects {
		if effect.instance != nil {
			return true
		}
	}
	return false
}

func (m *CreatureActor) DrawEffects(s *render.Scene3D) {
	if m == nil || s.Shadow {
		return
	}
	for _, e := range m.boneEffects {
		if e.instance != nil {
			e.instance.Draw(s)
		}
	}
	for _, e := range m.attackEffects {
		e.Draw(s)
	}
}

// creatureEffectWorld turns the creature's model matrix into the placement
// SetTransform expects. EFT space is the model space of the MON (the dragon
// breath paths start at the head, model -Z), but nativeEffectBasis reflects
// X/Z for skill placements, so the model matrix alone lands the effect 180°
// around Y: on the back instead of the mouth. Half a turn about Y cancels it.
func creatureEffectWorld(w render.M4) render.M4 {
	for _, i := range [...]int{0, 1, 2, 8, 9, 10} {
		w[i] = -w[i]
	}
	return w
}

func (m *CreatureActor) SubmitEffectsPortable(view render.M4, submit func(EffectPacket) error) error {
	for _, e := range m.boneEffects {
		if e.instance != nil {
			if err := e.instance.SubmitPortable(view, submit); err != nil {
				return err
			}
		}
	}
	for _, e := range m.attackEffects {
		if err := e.SubmitPortable(view, submit); err != nil {
			return err
		}
	}
	return nil
}
