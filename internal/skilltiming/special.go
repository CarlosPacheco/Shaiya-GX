package skilltiming

import "time"

const (
	// SpinDuration is how long the spin animation loops on screen.
	SpinDuration = 2 * time.Second
	// SpinCadence is the action time of the spins. Their ALT clip is a 200 ms
	// loop, which is not the length of the action.
	SpinCadence   = 800 * time.Millisecond
	StingerWindup = 10.0 / 30
	StingerSpeed  = 100.0
)

func Spin(id uint16) bool { return id == 38 || id == 156 }

func StingerContact(race, gender uint8) float32 {
	if race == 3 {
		if gender == 1 {
			return 18
		}
		return 24
	}
	if gender == 1 {
		return 24
	}
	return 26
}
