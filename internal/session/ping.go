package session

import (
	"sync/atomic"
	"time"
)

// Round trip of the native 0xA303 keepalive, timed on
// the network goroutines so the frame rate does not add to it.
type pingClock struct{ sent, rtt atomic.Int64 }

var pingPacket = []byte{0x03, 0xA3}

// Ping sends one probe unless the previous one is still unanswered.
func (w *World) Ping() {
	now := time.Now().UnixNano()
	if sent := w.ping.sent.Load(); sent != 0 && now-sent < int64(10*time.Second) {
		return
	}
	w.ping.sent.Store(now)
	_ = w.Send(pingPacket)
}

// RTT is the latest round trip; a probe pending for longer shows as that wait.
func (w *World) RTT() (time.Duration, bool) {
	rtt := w.ping.rtt.Load()
	if sent := w.ping.sent.Load(); sent != 0 {
		if wait := time.Now().UnixNano() - sent; rtt > 0 && wait > max(rtt, int64(time.Second)) {
			rtt = wait
		}
	}
	return time.Duration(rtt), rtt > 0
}

func (w *World) pong(p []byte) bool {
	if len(p) < 2 || p[0] != pingPacket[0] || p[1] != pingPacket[1] {
		return false
	}
	if sent := w.ping.sent.Swap(0); sent != 0 {
		w.ping.rtt.Store(max(time.Now().UnixNano()-sent, 1))
	}
	return true
}
