//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

// #include <bgfx/c99/bgfx.h>
import "C"

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"unsafe"

	gximage "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/woozymasta/bcn"
)

type Texture struct {
	handle        C.bgfx_texture_handle_t
	width, height int
	worldMip      bool
}

func (d *Device) UploadTexture(src gximage.Texture) (*Texture, error) {
	return d.uploadTexture(src, C.BGFX_SAMPLER_U_CLAMP|C.BGFX_SAMPLER_V_CLAMP)
}

func (d *Device) uploadWorldTexture(src gximage.Texture) (*Texture, error) {
	complete, err := worldMipChain(src)
	if err != nil {
		return nil, err
	}
	var texture *Texture
	if complete.DDS.Format == gximage.FormatRGBA {
		texture, err = uploadWorldRGBA(complete.DDS)
	} else {
		texture, err = d.UploadTexture(complete)
	}
	if err == nil {
		texture.worldMip = true
	}
	return texture, err
}

// Upload complete RGBA chains directly from bgfx-owned staging memory.
func uploadWorldRGBA(src *gximage.DDS) (*Texture, error) {
	w, h := src.W, src.H
	if !validTextureDimensions(w, h, int(C.bgfx_get_caps().limits.maxTextureSize)) ||
		len(src.Levels) != bits.Len(uint(max(w, h))) {
		return nil, fmt.Errorf("invalid bgfx world mip chain")
	}
	var size uint64
	for i, level := range src.Levels {
		expected := uint64(max(1, w>>i)) * uint64(max(1, h>>i)) * 4
		if uint64(len(level)) != expected {
			return nil, fmt.Errorf("invalid bgfx world mip level %d", i)
		}
		size += expected
	}
	if size > math.MaxUint32 || size > math.MaxInt {
		return nil, fmt.Errorf("bgfx world mip chain exceeds upload limit")
	}
	memory := C.bgfx_alloc(C.uint32_t(size))
	data := unsafe.Slice((*byte)(unsafe.Pointer(memory.data)), int(size))
	offset := 0
	for _, level := range src.Levels {
		offset += copy(data[offset:], level)
	}
	handle := C.bgfx_create_texture_2d(C.uint16_t(w), C.uint16_t(h), C.bool(len(src.Levels) > 1), 1,
		C.BGFX_TEXTURE_FORMAT_RGBA8, C.BGFX_SAMPLER_U_CLAMP|C.BGFX_SAMPLER_V_CLAMP, memory, 0)
	return textureResult(handle, w, h)
}

func (t *Texture) meshSampler(clamp bool) C.uint32_t {
	var flags C.uint32_t
	if t.worldMip {
		flags = C.BGFX_SAMPLER_MIP_POINT
	}
	if clamp {
		flags |= C.BGFX_SAMPLER_U_CLAMP | C.BGFX_SAMPLER_V_CLAMP
	}
	return flags
}

func worldMipChain(src gximage.Texture) (gximage.Texture, error) {
	var width, height int
	format := gximage.FormatRGBA
	var levels [][]byte
	var rgba []byte
	if dds := src.DDS; dds != nil {
		width, height, format = dds.W, dds.H, dds.Format
		count := bits.Len(uint(max(width, height)))
		if len(dds.Levels) == count {
			return src, nil
		}
		var err error
		rgba, err = dds.LevelRGBA(len(dds.Levels) - 1)
		if err != nil {
			return gximage.Texture{}, err
		}
		levels = append(make([][]byte, 0, count), dds.Levels...)
	} else if pixels := src.RGBA; pixels != nil {
		width, height, rgba = pixels.W, pixels.H, pixels.Pix
		levels = [][]byte{rgba}
	}
	if len(levels) == 0 || !validTextureDimensions(width, height, math.MaxUint16) {
		return gximage.Texture{}, fmt.Errorf("invalid world texture for bgfx")
	}
	w, h := max(1, width>>(len(levels)-1)), max(1, height>>(len(levels)-1))
	if uint64(len(rgba)) != uint64(w)*uint64(h)*4 {
		return gximage.Texture{}, fmt.Errorf("invalid world mip size for bgfx")
	}
	for w > 1 || h > 1 {
		nextW, nextH := max(1, w/2), max(1, h/2)
		rgba = downsampleWorldMip(rgba, w, h, nextW, nextH)
		level, err := encodeWorldMip(format, rgba, nextW, nextH)
		if err != nil {
			return gximage.Texture{}, err
		}
		levels = append(levels, level)
		w, h = nextW, nextH
	}
	return gximage.Texture{DDS: &gximage.DDS{W: width, H: height, Format: format, Levels: levels}}, nil
}

func encodeWorldMip(format gximage.Format, rgba []byte, w, h int) ([]byte, error) {
	opts := bcn.EncodeOptions{QualityLevel: bcn.QualityLevelFast, Workers: 1}
	switch format {
	case gximage.FormatRGBA:
		return rgba, nil
	case gximage.FormatDXT1:
		return bcn.EncodeBC1WithOptions(rgba, w, h, &opts)
	case gximage.FormatDXT3:
		return bcn.EncodeBC2WithOptions(rgba, w, h, &opts)
	case gximage.FormatDXT5:
		return bcn.EncodeBC3WithOptions(rgba, w, h, &opts)
	default:
		return nil, fmt.Errorf("invalid world mip format for bgfx: %d", format)
	}
}

func downsampleWorldMip(src []byte, width, height, nextWidth, nextHeight int) []byte {
	dst := make([]byte, nextWidth*nextHeight*4)
	for y := range nextHeight {
		y0, y1 := y*height/nextHeight, (y+1)*height/nextHeight
		for x := range nextWidth {
			x0, x1 := x*width/nextWidth, (x+1)*width/nextWidth
			var sum [4]int
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					pixel := src[(sy*width+sx)*4:][:4]
					for c, value := range pixel {
						sum[c] += int(value)
					}
				}
			}
			count := (y1 - y0) * (x1 - x0)
			i := (y*nextWidth + x) * 4
			for c, value := range sum {
				dst[i+c] = byte((value + count/2) / count)
			}
		}
	}
	return dst
}

func (d *Device) uploadTexture(src gximage.Texture, flags C.uint64_t) (*Texture, error) {
	limit := int(C.bgfx_get_caps().limits.maxTextureSize)
	if src.DDS != nil {
		dds, err := textureDDS(src.DDS, limit)
		if err != nil {
			return nil, err
		}
		handle := C.bgfx_create_texture(copyToBGFX(dds), flags, 0, nil)
		return textureResult(handle, src.DDS.W, src.DDS.H)
	}

	pixels := src.RGBA
	if pixels == nil || !validTextureDimensions(pixels.W, pixels.H, limit) ||
		uint64(pixels.W)*uint64(pixels.H)*4 != uint64(len(pixels.Pix)) || uint64(len(pixels.Pix)) > math.MaxUint32 {
		return nil, fmt.Errorf("invalid RGBA texture for bgfx")
	}
	handle := C.bgfx_create_texture_2d(C.uint16_t(pixels.W), C.uint16_t(pixels.H), false, 1,
		C.BGFX_TEXTURE_FORMAT_RGBA8, flags, copyToBGFX(pixels.Pix), 0)
	return textureResult(handle, pixels.W, pixels.H)
}

func textureResult(handle C.bgfx_texture_handle_t, w, h int) (*Texture, error) {
	if handle.idx == invalidHandle {
		return nil, fmt.Errorf("bgfx could not upload %dx%d texture", w, h)
	}
	return &Texture{handle: handle, width: w, height: h}, nil
}

func validTextureDimensions(w, h, limit int) bool {
	limit = min(limit, math.MaxUint16)
	return w > 0 && h > 0 && w <= limit && h <= limit
}

// bgfx_create_texture_2d takes either one level or a complete mip chain.
// A DDS container allows bgfx to retain the exact number of authored levels.
func textureDDS(src *gximage.DDS, limit int) ([]byte, error) {
	const headerSize = 128
	w, h := src.W, src.H
	if !validTextureDimensions(w, h, limit) || len(src.Levels) == 0 ||
		len(src.Levels) > bits.Len(uint(max(w, h))) {
		return nil, fmt.Errorf("invalid DDS texture dimensions or mip count")
	}

	var fourCC string
	var blockSize uint64
	switch src.Format {
	case gximage.FormatRGBA:
	case gximage.FormatDXT1:
		fourCC, blockSize = "DXT1", 8
	case gximage.FormatDXT3:
		fourCC, blockSize = "DXT3", 16
	case gximage.FormatDXT5:
		fourCC, blockSize = "DXT5", 16
	default:
		return nil, fmt.Errorf("unsupported DDS texture format %d", src.Format)
	}

	total := uint64(headerSize)
	for i, level := range src.Levels {
		width, height := uint64(max(1, w>>i)), uint64(max(1, h>>i))
		expected := width * height * 4
		if blockSize != 0 {
			expected = ((width + 3) / 4) * ((height + 3) / 4) * blockSize
		}
		if uint64(len(level)) != expected {
			return nil, fmt.Errorf("invalid byte count for DDS mip %d", i)
		}
		total += expected
	}
	if total > math.MaxUint32 || total > math.MaxInt {
		return nil, fmt.Errorf("DDS texture exceeds the bgfx memory limit")
	}

	const (
		requiredFlags = 0x1007 // caps, width, height and pixel format
		pitchFlag     = 0x8
		mipCountFlag  = 0x20000
		linearFlag    = 0x80000
		textureCap    = 0x1000
		mipChainCaps  = 0x400008 // complex and mipmap
	)
	data := make([]byte, headerSize, int(total))
	put := func(offset int, value uint32) { binary.LittleEndian.PutUint32(data[offset:], value) }
	copy(data, "DDS ")
	put(4, headerSize-4)
	put(12, uint32(h))
	put(16, uint32(w))
	put(76, 32) // DDS_PIXELFORMAT size
	flags, caps := uint32(requiredFlags), uint32(textureCap)
	if blockSize == 0 {
		flags |= pitchFlag
		put(20, uint32(w)*4)
		put(80, 0x41) // RGB and alpha pixels
		put(88, 32)
		for i := range 4 {
			put(92+i*4, 0xff<<(8*i))
		}
	} else {
		flags |= linearFlag
		put(20, uint32(len(src.Levels[0])))
		put(80, 4) // FourCC
		copy(data[84:], fourCC)
	}
	if len(src.Levels) > 1 {
		flags |= mipCountFlag
		caps |= mipChainCaps
		put(28, uint32(len(src.Levels)))
	}
	put(8, flags)
	put(108, caps)
	for _, level := range src.Levels {
		data = append(data, level...)
	}
	return data, nil
}

func (t *Texture) Size() (int, int) { return t.width, t.height }

func (t *Texture) Close() {
	if t != nil && t.width > 0 && t.handle.idx != invalidHandle {
		C.bgfx_destroy_texture(t.handle)
		t.handle.idx = invalidHandle
	}
}
