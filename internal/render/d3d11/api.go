package d3d11

import "embed"

//go:embed shaders/*.hlsl
var shaderFiles embed.FS

// ShaderSource returns the HLSL generated from one of the GX shaders.
func ShaderSource(name string) (string, error) {
	data, err := shaderFiles.ReadFile("shaders/" + name + ".hlsl")
	return string(data), err
}
