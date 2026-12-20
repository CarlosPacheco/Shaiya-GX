package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	vk "github.com/bbredesen/go-vk"
)

func vulkanBlendFactorGL(factor uint32) vk.BlendFactor {
	switch factor {
	case gl.ONE:
		return vk.BLEND_FACTOR_ONE
	case gl.SRC_COLOR:
		return vk.BLEND_FACTOR_SRC_COLOR
	case gl.ONE_MINUS_SRC_COLOR:
		return vk.BLEND_FACTOR_ONE_MINUS_SRC_COLOR
	case gl.SRC_ALPHA:
		return vk.BLEND_FACTOR_SRC_ALPHA
	case gl.ONE_MINUS_SRC_ALPHA:
		return vk.BLEND_FACTOR_ONE_MINUS_SRC_ALPHA
	case gl.DST_ALPHA:
		return vk.BLEND_FACTOR_DST_ALPHA
	case gl.ONE_MINUS_DST_ALPHA:
		return vk.BLEND_FACTOR_ONE_MINUS_DST_ALPHA
	case gl.DST_COLOR:
		return vk.BLEND_FACTOR_DST_COLOR
	case gl.ONE_MINUS_DST_COLOR:
		return vk.BLEND_FACTOR_ONE_MINUS_DST_COLOR
	case gl.SRC_ALPHA_SATURATE:
		return vk.BLEND_FACTOR_SRC_ALPHA_SATURATE
	default:
		return vk.BLEND_FACTOR_ZERO
	}
}
