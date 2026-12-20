package platform

import (
	"math"
	"time"
)

var repeatEpoch = time.Now()

// Windows' default keyboard repeat, which the original relies on: a half
// second before the first repeat, then about thirty a second.
const (
	repeatDelay    = .5
	repeatInterval = 1.0 / 30
)

// keyRepeater supplies the repeats of a held key. Many sessions deliver none
// (or a delay too long to feel continuous); once the system sends its own
// repeats for the hold, this stays out of the way.
type keyRepeater struct {
	held     bool
	next     float64
	systemOn bool
}

// step reports how many repeats are due at now (seconds). down is whether the
// key is held; system is whether the system sent a repeat since the last call.
func (r *keyRepeater) step(down, system bool, now float64) int {
	if !down {
		*r = keyRepeater{}
		return 0
	}
	if !r.held {
		*r = keyRepeater{held: true, next: now + repeatDelay}
		return 0
	}
	if system {
		r.systemOn = true
	}
	if r.systemOn || now < r.next {
		return 0
	}
	n := 1 + int(math.Floor((now-r.next)/repeatInterval))
	r.next += float64(n) * repeatInterval
	return min(n, 4)
}
