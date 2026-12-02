package vulkan

import (
	"fmt"

	vk "github.com/bbredesen/go-vk"
)

func (d *Device) allocate(requirements vk.MemoryRequirements, flags vk.MemoryPropertyFlags) (vk.DeviceMemory, error) {
	props := &d.memory
	for i, kind := range props.MemoryTypes[:props.MemoryTypeCount] {
		if requirements.MemoryTypeBits&(1<<i) != 0 && kind.PropertyFlags&flags == flags {
			memory, err := vk.AllocateMemory(d.logical, &vk.MemoryAllocateInfo{
				AllocationSize: requirements.Size, MemoryTypeIndex: uint32(i),
			}, nil)
			if err == nil && kind.PropertyFlags&vk.MEMORY_PROPERTY_DEVICE_LOCAL_BIT != 0 {
				d.gpuMemory[memory] = uint64(requirements.Size)
				d.gpuBytes += uint64(requirements.Size)
			}
			return memory, err
		}
	}
	return 0, fmt.Errorf("no Vulkan memory type with flags %#x", flags)
}

func (d *Device) free(memory vk.DeviceMemory) {
	d.gpuBytes -= d.gpuMemory[memory]
	delete(d.gpuMemory, memory)
	vk.FreeMemory(d.logical, memory, nil)
}

type allocation struct {
	size   vk.DeviceSize
	buffer vk.Buffer
	memory vk.DeviceMemory
}

func (d *Device) newBuffer(size vk.DeviceSize, usage vk.BufferUsageFlags, flags vk.MemoryPropertyFlags) (allocation, error) {
	a := allocation{size: size}
	var err error
	a.buffer, err = vk.CreateBuffer(d.logical, &vk.BufferCreateInfo{
		Size: size, Usage: usage, SharingMode: vk.SHARING_MODE_EXCLUSIVE,
	}, nil)
	if err != nil {
		return allocation{}, fmt.Errorf("create Vulkan buffer: %w", err)
	}
	a.memory, err = d.allocate(vk.GetBufferMemoryRequirements(d.logical, a.buffer), flags)
	if err == nil {
		err = vk.BindBufferMemory(d.logical, a.buffer, a.memory, 0)
	}
	if err != nil {
		a.close(d)
		return allocation{}, fmt.Errorf("bind Vulkan buffer memory: %w", err)
	}
	return a, nil
}

func (a *allocation) close(d *Device) {
	if a.buffer != 0 {
		vk.DestroyBuffer(d.logical, a.buffer, nil)
	}
	if a.memory != 0 {
		d.free(a.memory)
	}
	*a = allocation{}
}

type attachment struct {
	image  vk.Image
	memory vk.DeviceMemory
	view   vk.ImageView
	upload *uploadedImage
}

func (d *Device) newAttachment(extent vk.Extent3D, format vk.Format, usage vk.ImageUsageFlags, aspect vk.ImageAspectFlags) (attachment, error) {
	return d.newImage(extent, format, usage, subresources(aspect))
}

func (d *Device) newImage(extent vk.Extent3D, format vk.Format, usage vk.ImageUsageFlags, levels vk.ImageSubresourceRange) (attachment, error) {
	return d.newImageSamples(extent, format, usage, levels, vk.SAMPLE_COUNT_1_BIT)
}

func (d *Device) newImageSamples(extent vk.Extent3D, format vk.Format, usage vk.ImageUsageFlags, levels vk.ImageSubresourceRange, samples vk.SampleCountFlagBits) (attachment, error) {
	var a attachment
	var err error
	a.image, err = vk.CreateImage(d.logical, &vk.ImageCreateInfo{
		ImageType: vk.IMAGE_TYPE_2D, Format: format, Extent: extent, MipLevels: levels.LevelCount, ArrayLayers: 1,
		Samples: samples, Tiling: vk.IMAGE_TILING_OPTIMAL, Usage: usage,
		SharingMode: vk.SHARING_MODE_EXCLUSIVE, InitialLayout: vk.IMAGE_LAYOUT_UNDEFINED,
	}, nil)
	if err != nil {
		return attachment{}, fmt.Errorf("create Vulkan image: %w", err)
	}
	a.memory, err = d.allocate(vk.GetImageMemoryRequirements(d.logical, a.image), vk.MEMORY_PROPERTY_DEVICE_LOCAL_BIT)
	if err == nil {
		err = vk.BindImageMemory(d.logical, a.image, a.memory, 0)
	}
	if err == nil {
		a.view, err = vk.CreateImageView(d.logical, &vk.ImageViewCreateInfo{
			Image: a.image, ViewType: vk.IMAGE_VIEW_TYPE_2D, Format: format, SubresourceRange: levels,
		}, nil)
	}
	if err != nil {
		a.close(d)
		return attachment{}, fmt.Errorf("allocate Vulkan image storage or view: %w", err)
	}
	return a, nil
}

func (a *attachment) close(d *Device) {
	if a.upload != nil && a.upload.pending {
		a.upload.retired = true
		*a = attachment{}
		return
	}
	if a.view != 0 {
		vk.DestroyImageView(d.logical, a.view, nil)
	}
	if a.image != 0 {
		vk.DestroyImage(d.logical, a.image, nil)
	}
	if a.memory != 0 {
		d.free(a.memory)
	}
	*a = attachment{}
}

func subresources(aspect vk.ImageAspectFlags) vk.ImageSubresourceRange {
	return vk.ImageSubresourceRange{AspectMask: aspect, LevelCount: 1, LayerCount: 1}
}
