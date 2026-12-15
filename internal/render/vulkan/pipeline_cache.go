package vulkan

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"unsafe"

	vk "github.com/bbredesen/go-vk"
)

const maxPipelineCacheBytes = 32 << 20

// EnablePipelineCache restores the driver's compiled pipeline data for the
// interactive client. Offline renders keep their cache in memory.
func (d *Device) EnablePipelineCache(path string) {
	d.pipelineCachePath = path
}

func (d *Device) makePipelineCache() {
	info := vk.PipelineCacheCreateInfo{}
	if stat, err := os.Stat(d.pipelineCachePath); err == nil && stat.Size() <= maxPipelineCacheBytes {
		if data, err := os.ReadFile(d.pipelineCachePath); err == nil && len(data) <= maxPipelineCacheBytes && d.matchesPipelineCache(data) {
			info.InitialDataSize = uintptr(len(data))
			info.PInitialData = unsafe.Pointer(&data[0])
		}
	}
	cache, err := vk.CreatePipelineCache(d.logical, &info, nil)
	if err != nil && info.InitialDataSize != 0 {
		cache, _ = vk.CreatePipelineCache(d.logical, &vk.PipelineCacheCreateInfo{}, nil)
	}
	d.pipelineCache = cache
}

func (d *Device) matchesPipelineCache(data []byte) bool {
	if len(data) < 32 || binary.LittleEndian.Uint32(data[0:4]) != 32 || binary.LittleEndian.Uint32(data[4:8]) != 1 {
		return false
	}
	props := vk.GetPhysicalDeviceProperties(d.physical)
	return binary.LittleEndian.Uint32(data[8:12]) == props.VendorID &&
		binary.LittleEndian.Uint32(data[12:16]) == props.DeviceID &&
		bytes.Equal(data[16:32], props.PipelineCacheUUID[:])
}

func (d *Device) savePipelineCache() {
	path := d.pipelineCachePath
	if path == "" {
		return
	}
	data, err := vk.GetPipelineCacheData(d.logical, d.pipelineCache)
	if err != nil || len(data) <= 32 || len(data) > maxPipelineCacheBytes {
		return
	}
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	file, err := os.CreateTemp(dir, "vulkan-pipelines-*")
	if err != nil {
		return
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	closeErr := file.Close()
	if err == nil && closeErr == nil {
		_ = os.Rename(file.Name(), path)
	}
}
