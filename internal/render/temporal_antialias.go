package render

func TemporalJitter(frame uint64, width, height int) [2]float32 {
	if width <= 0 || height <= 0 {
		return [2]float32{}
	}
	halton := func(index, base int) float32 {
		var value float32
		scale := float32(1)
		for index > 0 {
			scale /= float32(base)
			value += scale * float32(index%base)
			index /= base
		}
		return value
	}
	i := int(frame%8) + 1
	return [2]float32{2 * (halton(i, 2) - .5) / float32(width), 2 * (halton(i, 3) - .5) / float32(height)}
}

func TemporalHistoryCompatible(view, projection, previousView, previousProjection M4) bool {
	if projection != previousProjection {
		return false
	}
	a, b := view.Inverse(), previousView.Inverse()
	delta := V3{a[12] - b[12], a[13] - b[13], a[14] - b[14]}
	forward := V3{view[2], view[6], view[10]}
	old := V3{previousView[2], previousView[6], previousView[10]}
	return delta.Len() < 10 && forward.Dot(old) > .5
}

func JitterProjection(p M4, jitter [2]float32) M4 {
	if jitter == [2]float32{} {
		return p
	}
	for row := 0; row < 4; row++ {
		p[row*4] += jitter[0] * p[row*4+3]
		p[row*4+1] += jitter[1] * p[row*4+3]
	}
	return p
}
