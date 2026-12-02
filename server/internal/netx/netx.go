// Package netx holds TCP helpers shared by the login and world servers.
package netx

import (
	"crypto/tls"
	"net"
	"time"
)

// Tune enables TCP keepalive (idle clients are never reaped; vanished peers
// are) and disables Nagle so small packets such as skill acks go out
// immediately.
func Tune(conn net.Conn) {
	if secure, ok := conn.(*tls.Conn); ok {
		conn = secure.NetConn()
	}
	tcp, ok := conn.(*net.TCPConn)
	if !ok {
		return
	}
	tcp.SetNoDelay(true)
	tcp.SetKeepAliveConfig(net.KeepAliveConfig{Enable: true, Idle: 10 * time.Second, Interval: 5 * time.Second, Count: 3})
}

// Frames splits a byte stream into length-prefixed Shaiya frames
// (length:u16 counts the whole frame).
type Frames struct{ buf []byte }

// Push appends received bytes and returns every complete frame. A frame
// length below 4 is a protocol error.
func (f *Frames) Push(data []byte) ([][]byte, bool) {
	f.buf = append(f.buf, data...)
	var frames [][]byte
	for len(f.buf) >= 2 {
		length := int(f.buf[0]) | int(f.buf[1])<<8
		if length < 4 {
			return frames, false
		}
		if len(f.buf) < length {
			break
		}
		frame := make([]byte, length)
		copy(frame, f.buf[:length])
		frames = append(frames, frame)
		f.buf = f.buf[length:]
	}
	if len(f.buf) == 0 {
		f.buf = nil
	}
	return frames, true
}

// Abort interrupts pending TLS/TCP IO before closing, so error handling cannot
// block simulation while attempting a graceful TLS close notification.
func Abort(conn net.Conn) { conn.SetDeadline(time.Now()); conn.Close() }
