package render

import (
	"log"
	"sort"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// A profile capture records, for a number of consecutive frames, how long
// each named phase of the frame takes on the GPU (timestamp queries) and on
// the CPU, and how many draw calls and triangles it submits. Results are read
// back once, after the capture, so the capture itself adds no stalls.

type profileBoundary struct {
	name       string
	timestamp  uint32
	primitives uint32
	cpu        time.Time
	calls      int
}

type profileFrame struct {
	boundaries []profileBoundary
	endStamp   uint32
	endCPU     time.Time
	endCalls   int
}

var profile struct {
	active    bool
	want      int
	frames    []profileFrame
	open      bool
	prefix    string
	primOpen  bool
	freeQuery []uint32
}

// ProfileActive reports whether a capture is running.
func ProfileActive() bool { return profile.active }

// ProfileStart begins a capture of the next n frames.
func ProfileStart(n int) {
	if profile.active || n <= 0 {
		return
	}
	profile.active, profile.want = true, n
	profile.frames = profile.frames[:0]
	profile.open = false
}

// ProfileFrameBegin opens a frame; call it where drawing starts.
func ProfileFrameBegin() {
	if !profile.active {
		return
	}
	profile.frames = append(profile.frames, profileFrame{})
	profile.open = true
}

func profileQuery() uint32 {
	var q uint32
	gl.GenQueries(1, &q)
	return q
}

func profileClosePrimitives() {
	if profile.primOpen {
		gl.EndQuery(0x8C87) // GL_PRIMITIVES_GENERATED
		profile.primOpen = false
	}
}

// ProfileScope prefixes the following phase names ("reflection: ").
func ProfileScope(prefix string) { profile.prefix = prefix }

// ProfilePhase ends the running phase and starts a new one.
func ProfilePhase(name string) {
	if !profile.active || !profile.open {
		return
	}
	f := &profile.frames[len(profile.frames)-1]
	profileClosePrimitives()
	b := profileBoundary{name: profile.prefix + name, timestamp: profileQuery(), primitives: profileQuery(), cpu: time.Now(), calls: drawCalls}
	gl.QueryCounter(b.timestamp, gl.TIMESTAMP)
	gl.BeginQuery(0x8C87, b.primitives)
	profile.primOpen = true
	f.boundaries = append(f.boundaries, b)
}

// ProfileFrameEnd closes the frame and, after the last one, logs the report.
func ProfileFrameEnd() {
	if !profile.active || !profile.open {
		return
	}
	f := &profile.frames[len(profile.frames)-1]
	profileClosePrimitives()
	f.endStamp, f.endCPU, f.endCalls = profileQuery(), time.Now(), drawCalls
	gl.QueryCounter(f.endStamp, gl.TIMESTAMP)
	profile.open = false
	if len(profile.frames) >= profile.want {
		profileReport()
		profile.active = false
	}
}

type profileTotal struct {
	name         string
	gpuNS, cpuNS float64
	calls        int
	triangles    int64
	frames       int
}

func profileReport() {
	stamp := func(id uint32) uint64 {
		var v uint64
		gl.GetQueryObjectui64v(id, gl.QUERY_RESULT, &v)
		return v
	}
	count := func(id uint32) int64 {
		var v uint64
		gl.GetQueryObjectui64v(id, gl.QUERY_RESULT, &v)
		return int64(v)
	}
	totals := map[string]*profileTotal{}
	var order []string
	var frameGPU, frameCPU float64
	var frameCalls int
	for i := range profile.frames {
		f := &profile.frames[i]
		if len(f.boundaries) == 0 {
			continue
		}
		first := f.boundaries[0]
		frameGPU += float64(stamp(f.endStamp) - stamp(first.timestamp))
		frameCPU += float64(f.endCPU.Sub(first.cpu))
		frameCalls += f.endCalls - first.calls
		for j, b := range f.boundaries {
			endStamp, endCPU, endCalls := f.endStamp, f.endCPU, f.endCalls
			if j+1 < len(f.boundaries) {
				n := f.boundaries[j+1]
				endStamp, endCPU, endCalls = n.timestamp, n.cpu, n.calls
			}
			t := totals[b.name]
			if t == nil {
				t = &profileTotal{name: b.name}
				totals[b.name] = t
				order = append(order, b.name)
			}
			t.gpuNS += float64(stamp(endStamp) - stamp(b.timestamp))
			t.cpuNS += float64(endCPU.Sub(b.cpu))
			t.calls += endCalls - b.calls
			t.triangles += count(b.primitives)
			t.frames++
		}
	}
	n := float64(len(profile.frames))
	var tris int64
	for _, t := range totals {
		tris += t.triangles
	}
	log.Printf("profile: %d frames, per frame: gpu=%.2fms cpu(submit)=%.2fms draw_calls=%d triangles=%d", len(profile.frames), frameGPU/n/1e6, frameCPU/n/1e6, frameCalls/len(profile.frames), tris/int64(len(profile.frames)))
	sort.SliceStable(order, func(i, j int) bool { return totals[order[i]].gpuNS > totals[order[j]].gpuNS })
	for _, name := range order {
		t := totals[name]
		log.Printf("profile phase: %-34s gpu=%6.2fms cpu=%6.2fms draws=%5d triangles=%8d", name, t.gpuNS/n/1e6, t.cpuNS/n/1e6, t.calls/len(profile.frames), t.triangles/int64(len(profile.frames)))
	}
	for i := range profile.frames {
		f := &profile.frames[i]
		for _, b := range f.boundaries {
			gl.DeleteQueries(1, &b.timestamp)
			gl.DeleteQueries(1, &b.primitives)
		}
		gl.DeleteQueries(1, &f.endStamp)
	}
	profile.frames = profile.frames[:0]
}
