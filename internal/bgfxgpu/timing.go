//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <bgfx/c99/bgfx.h>
#include "views.h"

typedef struct {
	double gpu_ms, water_ms;
	uint32_t gpu_frame, water_frame, draws, triangles, blits;
 uint64_t vram, capacity;
} gx_frame_timing;

static gx_frame_timing gx_read_frame_timing(void) {
	gx_frame_timing result = {0};
	const bgfx_stats_t* stats = bgfx_get_stats();
	if (!stats) return result;
	result.draws = stats->numDraw;
 result.blits = stats->numBlit;
 result.triangles = stats->numPrims[BGFX_TOPOLOGY_TRI_LIST] + stats->numPrims[BGFX_TOPOLOGY_TRI_STRIP];
 if (stats->gpuMemoryUsed > 0) {
  result.vram = (uint64_t)stats->gpuMemoryUsed;
 } else {
  if (stats->textureMemoryUsed > 0) result.vram += (uint64_t)stats->textureMemoryUsed;
  if (stats->rtMemoryUsed > 0) result.vram += (uint64_t)stats->rtMemoryUsed;
 }
 if (stats->gpuMemoryMax > 0) result.capacity = (uint64_t)stats->gpuMemoryMax;
	if (stats->gpuTimerFreq <= 0) return result;
	double scale = 1000.0 / stats->gpuTimerFreq;
	if (stats->gpuTimeEnd > stats->gpuTimeBegin) {
		result.gpu_ms = (stats->gpuTimeEnd - stats->gpuTimeBegin) * scale;
		result.gpu_frame = stats->gpuFrameNum;
	}
	for (uint16_t i = 0; i < stats->numViewStats; i++) {
		const bgfx_view_stats_t* view = &stats->viewStats[i];
		if (view->view == GX_VIEW_REFLECTION && view->gpuTimeEnd > view->gpuTimeBegin) {
			result.water_ms = (view->gpuTimeEnd - view->gpuTimeBegin) * scale;
			result.water_frame = view->gpuFrameNum;
			break;
		}
	}
	return result;
}

typedef struct {
 double cpu_ms, gpu_ms;
 uint32_t gpu_frame;
 bool present;
} gx_view_timing;

static void gx_read_view_timing(gx_view_timing* views, uint16_t count) {
 const bgfx_stats_t* stats = bgfx_get_stats();
 if (!stats) return;
 for (uint16_t i = 0; i < stats->numViewStats; i++) {
  const bgfx_view_stats_t* view = &stats->viewStats[i];
  if (view->view >= count) continue;
  gx_view_timing* timing = &views[view->view];
  timing->present = true;
  if (stats->cpuTimerFreq > 0 && view->cpuTimeEnd > view->cpuTimeBegin) {
   timing->cpu_ms = (view->cpuTimeEnd - view->cpuTimeBegin) * (1000.0 / stats->cpuTimerFreq);
  }
  if (stats->gpuTimerFreq > 0 && view->gpuTimeEnd > view->gpuTimeBegin) {
   timing->gpu_ms = (view->gpuTimeEnd - view->gpuTimeBegin) * (1000.0 / stats->gpuTimerFreq);
   timing->gpu_frame = view->gpuFrameNum;
  }
 }
}
*/
import "C"

// FrameTiming reports available GPU timestamps in milliseconds and draw count.
type FrameTiming struct {
	GPU, Water              float64
	GPUFrame, WaterFrame    uint32
	Draws, Triangles, Blits uint32
	VRAM, Capacity          uint64
}

func (d *Device) EnableFrameTiming() {
	C.bgfx_set_debug(C.BGFX_DEBUG_PROFILER, C.bgfx_frame_buffer_handle_t{idx: invalidHandle}, 0)
}

func (d *Device) FrameTiming() FrameTiming {
	timing := C.gx_read_frame_timing()
	return FrameTiming{
		GPU: float64(timing.gpu_ms), Water: float64(timing.water_ms),
		GPUFrame: uint32(timing.gpu_frame), WaterFrame: uint32(timing.water_frame),
		Draws: uint32(timing.draws), Triangles: uint32(timing.triangles), Blits: uint32(timing.blits), VRAM: uint64(timing.vram), Capacity: uint64(timing.capacity),
	}
}

// AdapterIDs identifies the GPU selected by the active BGFX backend.
func (d *Device) AdapterIDs() (vendor, device uint16) {
	caps := C.bgfx_get_caps()
	if caps == nil {
		return 0, 0
	}
	return uint16(caps.vendorId), uint16(caps.deviceId)
}

var viewTimingNames = [...]string{
	C.GX_VIEW_SELF_SHADOW:     "self shadow",
	C.GX_VIEW_REFLECTION_SKY:  "reflection sky",
	C.GX_VIEW_REFLECTION:      "reflection",
	C.GX_VIEW_SKY:             "sky",
	C.GX_VIEW_WORLD:           "world",
	C.GX_VIEW_WATER_COPY:      "water copy",
	C.GX_VIEW_TRANSLUCENT:     "translucent",
	C.GX_VIEW_TEMPORAL:        "TAA",
	C.GX_VIEW_DEPTH_SAMPLE:    "depth sample",
	C.GX_VIEW_DEPTH_TRANSFER:  "depth transfer",
	C.GX_VIEW_PORTRAIT:        "portrait",
	C.GX_VIEW_EQUIPMENT:       "equipment preview",
	C.GX_VIEW_EMBLEM:          "emblem preview",
	C.GX_VIEW_INSPECT:         "inspection preview",
	C.GX_VIEW_MALL:            "mall preview",
	C.GX_VIEW_APPEARANCE:      "appearance preview",
	C.GX_VIEW_FXAA:            "FXAA",
	C.GX_VIEW_GLOW_DOWNSAMPLE: "glow downsample",
	C.GX_VIEW_GLOW_FILTER:     "glow filter",
	C.GX_VIEW_GLOW_COMPOSITE:  "glow composite",
	C.GX_VIEW_UI:              "UI",
	C.GX_VIEW_BRIGHTNESS:      "brightness",
}

type ViewTiming struct {
	Name     string
	CPU, GPU float64
	GPUFrame uint32
}

// ViewTimings visits the CPU and GPU durations that the backend reported.
func (d *Device) ViewTimings(visit func(ViewTiming)) {
	var timings [len(viewTimingNames)]C.gx_view_timing
	C.gx_read_view_timing(&timings[0], C.uint16_t(len(timings)))
	for i, timing := range timings {
		if bool(timing.present) {
			visit(ViewTiming{viewTimingNames[i], float64(timing.cpu_ms), float64(timing.gpu_ms), uint32(timing.gpu_frame)})
		}
	}
}
