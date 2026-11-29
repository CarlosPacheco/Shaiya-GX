package app

import (
	"encoding/json"
	"fmt"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type layoutActor struct {
	Index int
	Type  uint8
	ID    uint16
	Pos   [4]float32
}

type layoutActorArea struct {
	Index int
	Box   [6]float32
}

type layoutActors struct {
	Kind   int
	Areas  []layoutActorArea
	Actors []layoutActor
	cells  map[[2]int][]layoutActor
	models map[sdata.NPCKey]*scene.CreatureActor
}

func (a *App) LoadLayoutActors(raw []byte) error {
	var data layoutActors
	if err := json.Unmarshal(raw, &data); err != nil {
		return err
	}
	data.cells = map[[2]int][]layoutActor{}
	for _, entry := range data.Actors {
		cell := layoutActorCell(entry.Pos[0], entry.Pos[2])
		data.cells[cell] = append(data.cells[cell], entry)
	}
	data.Actors = nil
	data.models = map[sdata.NPCKey]*scene.CreatureActor{}
	a.editorActors = data
	return nil
}

// GX's native visibility uses a 5×5 neighborhood of 40-unit cells.
func layoutActorCell(x, z float32) [2]int {
	return [2]int{int(math.Floor(float64(x) / 40)), int(math.Floor(float64(z) / 40))}
}

func (a *App) visitNearbyLayoutActors(visit func(layoutActor)) {
	if a.editorActors.Kind != a.editorRegionKind {
		return
	}
	eye := a.wv.cameraEye
	center := layoutActorCell(eye[0], eye[2])
	for z := center[1] - 2; z <= center[1]+2; z++ {
		for x := center[0] - 2; x <= center[0]+2; x++ {
			for _, entry := range a.editorActors.cells[[2]int{x, z}] {
				visit(entry)
			}
		}
	}
}

func (a *App) layoutActorPosition(entry layoutActor) render.V3 {
	pos := render.V3{entry.Pos[0], entry.Pos[1], entry.Pos[2]}
	if a.editorRegionKind == 7 && a.wv.world.HasTerrain() {
		pos[1] = a.wv.world.Height(pos[0], pos[2])
	}
	return pos
}

func (a *App) drawLayoutActors() {
	if a.editorRegionKind != 7 && a.editorRegionKind != 8 || a.editorActors.Kind != a.editorRegionKind {
		return
	}
	npc := a.editorRegionKind == 8
	if npc {
		a.loadNPCs()
	}
	s := a.scene3d
	frustum := render.ViewFrustum(s.View, s.VisibilityProjection())
	if s.Shadow || s.ClipPlane != [4]float32{} {
		return
	}
	budget := 3
	updated := map[*scene.CreatureActor]bool{}
	a.visitNearbyLayoutActors(func(entry layoutActor) {
		key := sdata.NPCKey{Type: entry.Type, ID: entry.ID}
		model, loaded := a.editorActors.models[key]
		if !loaded && budget > 0 {
			budget--
			if npc {
				if def, ok := a.npcDefs[key]; ok {
					model, _ = a.assets.BuildNPC(def)
				}
			} else {
				model, _ = a.assets.BuildMonster(entry.ID)
			}
			a.editorActors.models[key] = model
		}
		if model == nil {
			return
		}
		pos := a.layoutActorPosition(entry)
		yaw := float64(entry.Pos[3])
		sin, cos := math.Sincos(yaw)
		model.SetTransform(render.Basis(pos, render.V3{-float32(sin), 0, -float32(cos)}, render.V3{0, 1, 0}))
		if model.Visible(frustum, s.ClipPlane) {
			if !updated[model] {
				model.Update(float32(a.frameDT))
				updated[model] = true
			}
			model.Draw(a.skinner, s)
		}
	})
}

func (a *App) visitLayoutActorRegions(visit func(int, layoutRegion)) {
	if a.editorActors.Kind != a.editorRegionKind {
		return
	}
	if a.editorRegionKind == 8 {
		a.visitNearbyLayoutActors(func(entry layoutActor) {
			visit(entry.Index, layoutRegion{center: a.layoutActorPosition(entry).Add(render.V3{0, 1, 0}),
				radius: 1, sphere: true, label: fmt.Sprintf("NPC %d/%d", entry.Type, entry.ID)})
		})
		return
	}
	eye := a.wv.cameraEye
	cell := layoutActorCell(eye[0], eye[2])
	for _, area := range a.editorActors.Areas {
		b := area.Box
		lo := layoutActorCell(min(b[0], b[3]), min(b[2], b[5]))
		hi := layoutActorCell(max(b[0], b[3]), max(b[2], b[5]))
		if lo[0] <= cell[0]+2 && hi[0] >= cell[0]-2 && lo[1] <= cell[1]+2 && hi[1] >= cell[1]-2 {
			visit(area.Index, layoutRegion{box: world.Box{
				Min: world.Vec3{b[0], b[1], b[2]}, Max: world.Vec3{b[3], b[4], b[5]}},
				label: fmt.Sprintf("Area %d", area.Index)})
		}
	}
}
