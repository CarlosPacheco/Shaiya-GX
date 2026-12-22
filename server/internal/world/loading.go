package world

import (
	"time"
)

// loadingLimit releases a character whose client never reports the end.
const loadingLimit = 2 * time.Minute

func (s *Session) handleLoading(p []byte) {
	if s.char == nil || len(p) != 3 {
		return
	}
	if p[2] != 0 {
		// Only ahead of the map-load acknowledgement: it is no shield in play.
		if s.awaitingMapLoad {
			s.loadingUntil = time.Now().Add(loadingLimit)
		}
		return
	}
	s.endLoading()
}

func (s *Session) endLoading() {
	if s.loadingUntil.IsZero() {
		return
	}
	s.loadingUntil = time.Time{}
	if s.player != nil {
		s.setLoading(false)
	}
}

// setLoading hides the character from others and from monsters, or shows it.
func (s *Session) setLoading(on bool) {
	if s.player.loading.Swap(on) == on {
		return
	}
	s.syncVisibility()
	s.refreshUserView()
}

func (s *Session) tickLoading(now time.Time) {
	// A client that never reports its new map is not hidden forever.
	if !s.arrivalUntil.IsZero() && now.After(s.arrivalUntil) {
		s.arrivalUntil, s.loadingUntil = time.Time{}, time.Time{}
		if s.player != nil {
			s.setLoading(false)
		}
	}
	if !s.loadingUntil.IsZero() && now.After(s.loadingUntil) {
		s.endLoading()
	}
}
