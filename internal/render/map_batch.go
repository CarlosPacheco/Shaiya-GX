package render

const (
	defaultMapMaxVertices = 128 << 20
	defaultMapMaxIndices  = 64 << 20
)

// MapBatch retains immutable geometry and placements for one map. Each camera
// uploads only its ordered draw commands, materials and placement IDs.
type MapBatch struct {
	Transforms            []M4
	packed                packedMap
	staticTransformPrefix int
	packedCooldown        int

	draws    []mapDraw
	visible  []uint32
	fallback []M4
}

type mapDraw struct {
	mesh          *Mesh
	tex, lightmap *Texture
	first, count  int
	alpha         float32
	unlit         bool
}

func (b *MapBatch) Placements(ids []uint32) int {
	first := len(b.visible)
	b.visible = append(b.visible, ids...)
	return first
}

// SetStaticTransformPrefix declares how many leading transforms remain fixed
// until the next call. Any transforms appended after the prefix may change.
func (b *MapBatch) SetStaticTransformPrefix(count int) {
	b.staticTransformPrefix = count
	clear(b.packed.static)
}

func (b *MapBatch) Add(mesh *Mesh, tex, lightmap *Texture, alpha float32, first, count int) {
	b.add(mesh, tex, lightmap, alpha, false, first, count)
}

// AddTranslucent queues a blended world-model draw (alpha test disabled,
// two-sided) for DrawTranslucent while preserving exact submission order.
func (b *MapBatch) AddTranslucent(mesh *Mesh, tex *Texture, lit bool, first, count int) {
	b.add(mesh, tex, nil, -1, !lit, first, count)
}

func (b *MapBatch) add(mesh *Mesh, tex, lightmap *Texture, alpha float32, unlit bool, first, count int) {
	if mesh == nil || mesh.Count == 0 || count <= 0 {
		return
	}
	if n := len(b.draws); n > 0 {
		last := &b.draws[n-1]
		if last.mesh == mesh && last.tex == tex && last.lightmap == lightmap && last.alpha == alpha && last.unlit == unlit && last.first+last.count == first {
			last.count += count
			return
		}
	}
	b.draws = append(b.draws, mapDraw{mesh, tex, lightmap, first, count, alpha, unlit})
}

func (b *MapBatch) Draw(s *Scene3D) {
	if len(b.draws) == 0 {
		b.visible = b.visible[:0]
		return
	}
	if !b.drawPacked(s, false) {
		b.drawSerial(s, b.draws)
	}
	clear(b.draws)
	b.draws, b.visible = b.draws[:0], b.visible[:0]
}

// DrawTranslucent renders queued translucent world models in exact submission
// order with source-alpha blending, read-only depth testing and two-sided faces,
// matching BeginTranslucentWorldModels / DrawTranslucentWorldModel.
func (b *MapBatch) DrawTranslucent(s *Scene3D) {
	if len(b.draws) == 0 || s.Shadow {
		clear(b.draws)
		b.draws, b.visible = b.draws[:0], b.visible[:0]
		return
	}
	s.BeginTranslucentWorldModels()
	if !b.drawPacked(s, true) {
		for _, d := range b.draws {
			b.drawSerialTranslucentOne(s, d)
		}
	}
	s.EndTranslucentWorldModels()
	clear(b.draws)
	b.draws, b.visible = b.draws[:0], b.visible[:0]
}

func (b *MapBatch) drawSerialTranslucentOne(s *Scene3D, d mapDraw) {
	b.fallback = b.fallback[:0]
	for _, id := range b.visible[d.first : d.first+d.count] {
		b.fallback = append(b.fallback, b.Transforms[id])
	}
	s.DrawTranslucentWorldModel(d.mesh, d.tex, b.fallback, !d.unlit)
}

func (b *MapBatch) drawSerial(s *Scene3D, draws []mapDraw) {
	for _, d := range draws {
		if d.lightmap != nil {
			s.drawLightmapped(d.mesh, d.tex, d.lightmap, true)
		} else if d.count == 1 {
			s.DrawVisibleWorldModel(d.mesh, d.tex, b.Transforms[b.visible[d.first]], d.alpha)
		} else {
			b.fallback = b.fallback[:0]
			for _, id := range b.visible[d.first : d.first+d.count] {
				b.fallback = append(b.fallback, b.Transforms[id])
			}
			s.SetInstances(b.fallback)
			s.DrawWorldInstanced(d.mesh, d.tex, d.alpha)
		}
	}
}

func (b *MapBatch) Trim() {

	for key := range b.packed.locations {
		if key.mesh.vbo == 0 {
			b.packed.close()
			break
		}
	}

}

func (b *MapBatch) Delete() {
	b.packed.close()
	*b = MapBatch{}
}
