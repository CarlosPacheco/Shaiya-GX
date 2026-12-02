package netx

import (
	"io"
	"net"
	"testing"
	"time"
)

func TestWriterOrderAndDrain(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	w := NewWriter(a, 8, 1024)
	packet := []byte{1}
	if err := w.Write(packet); err != nil {
		t.Fatal(err)
	}
	packet[0] = 99
	if err := w.WriteImmutable([]byte{2, 3}); err != nil {
		t.Fatal(err)
	}
	got := make(chan []byte, 1)
	go func() {
		b.SetReadDeadline(time.Now().Add(time.Second))
		buf := make([]byte, 3)
		_, err := io.ReadFull(b, buf)
		if err != nil {
			got <- nil
		} else {
			got <- buf
		}
	}()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if s := <-got; string(s) != string([]byte{1, 2, 3}) {
		t.Fatal(s)
	}
}
func TestWriterOverflowClosesSlowPeer(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	w := NewWriter(a, 1, 4)
	if err := w.Write([]byte{1, 2, 3, 4}); err != nil {
		t.Fatal(err)
	}
	if err := w.Write([]byte{5}); err != ErrBackpressure {
		t.Fatal(err)
	}
	if err := w.Close(); err != ErrBackpressure {
		t.Fatal(err)
	}
}

func TestWriterReleasesQueuedPacketsAfterSocketFailure(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	w := NewWriter(a, 64, 1<<20)
	for range 48 {
		if err := w.WriteImmutable(make([]byte, 4096)); err != nil {
			t.Fatal(err)
		}
	}
	b.Close()
	if err := w.Close(); err == nil {
		t.Fatal("expected a socket write error")
	}
	if pending := len(w.queue); pending != 0 {
		t.Fatalf("closed writer retained %d queued buffers", pending)
	}
}

func BenchmarkQueuedBroadcastPacket(b *testing.B) {
	packet := make([]byte, 24)
	for _, immutable := range []bool{false, true} {
		name := "copied"
		if immutable {
			name = "shared"
		}
		b.Run(name, func(b *testing.B) {
			w := &Writer{queue: make(chan []byte, 1), maxBytes: 1024}
			b.ReportAllocs()
			for b.Loop() {
				if err := w.write(packet, immutable); err != nil {
					b.Fatal(err)
				}
				<-w.queue
				w.bytes -= len(packet)
				writerBytes.Add(-int64(len(packet)))
			}
		})
	}
}
