package render

import "math"

// ProjectLabel projects a world anchor to UI coordinates and forward depth.
func ProjectLabel(p V3, vp M4, w, h int) (int, int, float32, bool) {
	x := p[0]*vp[0] + p[1]*vp[4] + p[2]*vp[8] + vp[12]
	y := p[0]*vp[1] + p[1]*vp[5] + p[2]*vp[9] + vp[13]
	z := p[0]*vp[2] + p[1]*vp[6] + p[2]*vp[10] + vp[14]
	cw := p[0]*vp[3] + p[1]*vp[7] + p[2]*vp[11] + vp[15]
	if cw <= 0 || z < 0 || z > cw || x < -cw || x > cw || y < -cw || y > cw {
		return 0, 0, 0, false
	}
	return int((x/cw + 1) * float32(w) / 2), int((1 - y/cw) * float32(h) / 2), z / cw, true
}

func ScreenRay(x, y, w, h int, vp M4) (V3, V3, bool) {
	if w <= 0 || h <= 0 || x < 0 || y < 0 || x >= w || y >= h {
		return V3{}, V3{}, false
	}
	inv := vp.Inverse()
	sx, sy := (float32(x)+.5)*2/float32(w)-1, 1-(float32(y)+.5)*2/float32(h)
	unproject := func(z float32) (V3, bool) {
		cw := sx*inv[3] + sy*inv[7] + z*inv[11] + inv[15]
		if cw == 0 || math.IsNaN(float64(cw)) || math.IsInf(float64(cw), 0) {
			return V3{}, false
		}
		p := V3{(sx*inv[0] + sy*inv[4] + z*inv[8] + inv[12]) / cw, (sx*inv[1] + sy*inv[5] + z*inv[9] + inv[13]) / cw, (sx*inv[2] + sy*inv[6] + z*inv[10] + inv[14]) / cw}
		for _, v := range p {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				return V3{}, false
			}
		}
		return p, true
	}
	near, ok := unproject(0)
	far, farOK := unproject(1)
	if !ok || !farOK || far.Sub(near).Len() == 0 {
		return V3{}, V3{}, false
	}
	return near, far.Sub(near).Norm(), true
}

func RayBox(origin, direction, lo, hi V3) (float32, bool) {
	near, _, hit := RayBoxInterval(origin, direction, lo, hi)
	return near, hit
}

// RayBoxInterval returns the entry and exit distances of a ray through a box.
func RayBoxInterval(origin, direction, lo, hi V3) (float32, float32, bool) {
	near, far := float32(0), float32(math.MaxFloat32)
	for axis := range 3 {
		if direction[axis] == 0 {
			if origin[axis] < lo[axis] || origin[axis] > hi[axis] {
				return 0, 0, false
			}
			continue
		}
		a, b := (lo[axis]-origin[axis])/direction[axis], (hi[axis]-origin[axis])/direction[axis]
		if a > b {
			a, b = b, a
		}
		near, far = max(near, a), min(far, b)
		if near > far {
			return 0, 0, false
		}
	}
	return near, far, true
}
