package vulkan

import (
	"encoding/binary"
	"math"

	vk "github.com/bbredesen/go-vk"
)

type frameTiming struct {
	pool      vk.QueryPool
	ticksToMS float64
	mask      uint64
	total     float64
	samples   int
}

func (f *Frame) EnableTiming() {
	if f.device.dx != nil {
		return // no GPU timer yet
	}
	if f.timing.pool != 0 {
		return
	}
	d := f.device
	bits := vk.GetPhysicalDeviceQueueFamilyProperties(d.physical)[d.family].TimestampValidBits
	if bits == 0 {
		return
	}
	pool, err := vk.CreateQueryPool(d.logical, &vk.QueryPoolCreateInfo{QueryType: vk.QUERY_TYPE_TIMESTAMP, QueryCount: 2}, nil)
	if err != nil {
		return
	}
	period := vk.GetPhysicalDeviceProperties(d.physical).Limits.TimestampPeriod
	f.timing = frameTiming{pool: pool, ticksToMS: float64(period) / 1e6, mask: math.MaxUint64 >> (64 - bits)}
}

func (f *Frame) TakeTimingSamples() (float64, int) {
	total, samples := f.timing.total, f.timing.samples
	f.timing.total, f.timing.samples = 0, 0
	return total, samples
}

func (f *Frame) collectTiming() {
	t := &f.timing
	if t.pool == 0 {
		return
	}
	var data [16]byte
	if vk.GetQueryPoolResults(f.device.logical, t.pool, 0, 2, data[:], 8, vk.QUERY_RESULT_64_BIT) == nil {
		start, end := binary.NativeEndian.Uint64(data[:8]), binary.NativeEndian.Uint64(data[8:])
		t.total += float64((end-start)&t.mask) * t.ticksToMS
		t.samples++
	}
}
