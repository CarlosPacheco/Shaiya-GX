package app

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// Better Skies: the five times of day a map can be painted in.
type daySky struct {
	zenith, horizon, glow render.V3
	light, lift           render.V3 // how the scenery is lit: a multiplier and a shadow tint
	sun                   render.V3 // towards the sun, or the moon at night
	disc, stars           float32
	rays                  float32 // strength of Better Illumination's shafts
	lamps                 float32 // how much effects light their surroundings at night
}

// Morning, afternoon, sunset, dusk and night, in the order of /day 1..5.
var daySkies = [5]daySky{
	{zenith: render.V3{.27, .44, .69}, horizon: render.V3{.77, .58, .53}, glow: render.V3{.86, .66, .45},
		light: render.V3{1.06, .98, .93}, lift: render.V3{.025, .018, .035}, sun: render.V3{.86, .28, .43}, disc: .045, rays: 1.0},
	{zenith: render.V3{.15, .39, .75}, horizon: render.V3{.57, .72, .86}, glow: render.V3{.92, .88, .76},
		light: render.V3{1.03, 1.02, 1}, sun: render.V3{0, .643, .766}, disc: .035, rays: .75},
	{zenith: render.V3{.29, .28, .56}, horizon: render.V3{1, .53, .27}, glow: render.V3{1, .66, .28},
		light: render.V3{1.11, .83, .66}, lift: render.V3{.04, .005, .04}, sun: render.V3{-.80, .12, .59}, disc: .03, rays: 1.25},
	{zenith: render.V3{.09, .10, .29}, horizon: render.V3{.60, .34, .55}, glow: render.V3{.95, .50, .52},
		light: render.V3{.70, .63, .87}, lift: render.V3{.025, .012, .06}, sun: render.V3{-.84, .03, .54}, disc: .05, stars: .35, rays: .85, lamps: .3},
	{zenith: render.V3{.030, .055, .145}, horizon: render.V3{.145, .22, .38}, glow: render.V3{.70, .78, .95},
		light: render.V3{.55, .63, .87}, lift: render.V3{.018, .031, .064}, sun: render.V3{-.34, .52, .78}, disc: .03, stars: 1, rays: .55, lamps: 1},
}

// clockSky follows the player's own clock, as the minimap does.
func clockSky(hour int) int {
	switch {
	case hour >= 6 && hour < 11:
		return 0
	case hour >= 11 && hour < 17:
		return 1
	case hour >= 17 && hour < 19:
		return 2
	case hour >= 19 && hour < 21:
		return 3
	}
	return 4
}

type dayView struct {
	chosen  int // /day 1..5; zero follows the clock
	current daySky
	started bool
	seconds float32
}

// index is the time of day in force: the /day choice, else the clock's.
func (d *dayView) index() int {
	if d.chosen > 0 {
		return d.chosen - 1
	}
	return clockSky(time.Now().Hour())
}

// update eases towards the wanted time of day over a couple of seconds.
func (d *dayView) update(dt float32) daySky {
	want := daySkies[d.index()]
	d.seconds += dt
	if d.seconds > 3600 {
		d.seconds -= 3600
	}
	if !d.started {
		d.current, d.started = want, true
		return d.current
	}
	t := min(max(dt, 0)*1.5, 1)
	mix := func(a *render.V3, b render.V3) { *a = a.Add(b.Sub(*a).Scale(t)) }
	c := &d.current
	mix(&c.zenith, want.zenith)
	mix(&c.horizon, want.horizon)
	mix(&c.glow, want.glow)
	mix(&c.light, want.light)
	mix(&c.lift, want.lift)
	mix(&c.sun, want.sun)
	c.disc += (want.disc - c.disc) * t
	c.stars += (want.stars - c.stars) * t
	c.rays += (want.rays - c.rays) * t
	c.lamps += (want.lamps - c.lamps) * t
	return d.current
}

// fog is the horizon a little dimmed, greyed by bad weather.
func (s daySky) fog(overcast float32) render.V3 {
	c := s.horizon.Scale(.92)
	grey := float32(math.Min(1, float64(.299*c[0]+.587*c[1]+.114*c[2])*.95))
	return c.Add(render.V3{grey, grey, grey}.Sub(c).Scale(.7 * overcast))
}

// palette packs the sky for the shader.
func (s daySky) palette(overcast, seconds float32) render.M4 {
	sun := s.sun.Norm()
	return render.M4{
		s.zenith[0], s.zenith[1], s.zenith[2], s.stars,
		s.horizon[0], s.horizon[1], s.horizon[2], overcast,
		s.glow[0], s.glow[1], s.glow[2], seconds,
		sun[0], sun[1], sun[2], s.disc,
	}
}

// sunRays places the shafts of light where the painted sun or moon stands, seen
// by this camera; they fade out as it turns away and under bad weather.
func (s daySky) sunRays(view render.M4, width, height int, fovY, overcast float32) vulkan.SunRays {
	sun := s.sun.Norm()
	x := sun[0]*view[0] + sun[1]*view[4] + sun[2]*view[8]
	y := sun[0]*view[1] + sun[1]*view[5] + sun[2]*view[9]
	z := sun[0]*view[2] + sun[1]*view[6] + sun[2]*view[10]
	facing := min(max((z-.15)/.45, 0), 1)
	if facing <= 0 || width <= 0 || height <= 0 {
		return vulkan.SunRays{}
	}
	tan := float32(math.Tan(float64(fovY) / 2))
	return vulkan.SunRays{
		X:        .5 + .5*x/(z*tan*float32(width)/float32(height)),
		Y:        .5 + .5*y/(z*tan),
		Color:    s.glow,
		Strength: .65 * s.rays * facing * (1 - .8*min(max(overcast, 0), 1)),
	}
}

// dayCommand handles the client-side GM command /day.
func (a *App) dayCommand(text string) bool {
	fields := strings.Fields(text)
	if len(fields) == 0 || !strings.EqualFold(fields[0], "/day") || a.state == nil || !a.state.Self.IsGM || a.wv == nil {
		return false
	}
	n := -1
	if len(fields) == 2 {
		if v, err := strconv.Atoi(fields[1]); err == nil && v >= 0 && v <= len(daySkies) {
			n = v
		}
	}
	if n >= 0 {
		a.wv.day.chosen = n
	}
	return true
}
