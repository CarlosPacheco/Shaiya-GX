package main

import "math"

type placementAdjustment struct {
	keys        uint8
	height, yaw float64
	heightRest  float64
	yawRest     float64
}

func (p *placementAdjustment) update(keys uint8, dt float64) {
	for i, step := range [...]float64{.1, -.1, -5, 5} {
		if keys&(1<<i) != 0 && p.keys&(1<<i) == 0 {
			if i < 2 {
				p.height += step
			} else {
				p.yaw += step
			}
		}
	}
	p.keys = keys
	axis := func(i, j int) float64 { return float64(keys>>i&1) - float64(keys>>j&1) }
	p.height += consumePlacementStep(&p.heightRest, axis(0, 1)*3, dt, .01)
	p.yaw = math.Mod(p.yaw+consumePlacementStep(&p.yawRest, axis(3, 2)*50, dt, 1), 360)
	p.height = max(-10000, min(10000, p.height))
}

func consumePlacementStep(remainder *float64, rate, dt, step float64) float64 {
	if rate == 0 {
		*remainder = 0
		return 0
	}
	*remainder += rate * dt
	value := math.Trunc((*remainder+math.Copysign(1e-9, *remainder))/step) * step
	*remainder -= value
	return value
}
