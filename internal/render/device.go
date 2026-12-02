// Package render draws with OpenGL 3.3 Core.
package render

import (
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/go-gl/glfw/v3.4/glfw"
)

var nativeClipDepth bool
var coreTextureBufferTexels int
var coreVertexAtlas bool

var graphicsAPILabel = "OpenGL --"
var gpuRenderer, gpuVendor string

// GPUName reports the driver renderer and vendor strings.
func GPUName() (renderer, vendor string) { return gpuRenderer, gpuVendor }

// GraphicsAPILabel reports the API used by the initialized renderer.
func GraphicsAPILabel() string { return graphicsAPILabel }

var skinCrowdSupported bool

// Init loads the OpenGL 3.3 entry points and enables debug logging when requested.
func Init(debug bool) error {
	return initDevice(debug, glfw.GetProcAddress)
}

func initDevice(debug bool, resolve func(string) unsafe.Pointer) error {
	graphicsAPILabel = "OpenGL --"
	address := func(name string) unsafe.Pointer {
		p := resolve(name)
		// A driver lookup can return a failure sentinel instead of NULL.
		switch uintptr(p) {
		case 0, 1, 2, 3, ^uintptr(0):
			return nil
		}
		return p
	}
	err := gl.InitWithProcAddrFunc(address)
	if err != nil {
		return fmt.Errorf("load OpenGL entry points: %w", err)
	}
	var major, minor int32
	gl.GetIntegerv(gl.MAJOR_VERSION, &major)
	gl.GetIntegerv(gl.MINOR_VERSION, &minor)
	renderer := gl.GoStr(gl.GetString(gl.RENDERER))
	gpuRenderer, gpuVendor = renderer, gl.GoStr(gl.GetString(gl.VENDOR))
	// Zink can return invalid vertex data from buffer textures while
	// compiling its pipelines on a cold shader cache.
	coreVertexAtlas = strings.HasPrefix(strings.ToLower(renderer), "zink")
	if coreVertexAtlas {
		log.Printf("OpenGL 3.3 renderer: using 2D vertex textures for Zink")
	}
	log.Printf("OpenGL %s, %s (vendor=%q GLSL=%q)",
		gl.GoStr(gl.GetString(gl.VERSION)), renderer,
		gl.GoStr(gl.GetString(gl.VENDOR)), gl.GoStr(gl.GetString(gl.SHADING_LANGUAGE_VERSION)))
	if major < 3 || major == 3 && minor < 3 {
		return fmt.Errorf("OpenGL 3.3 Core is required, the driver offers %d.%d", major, minor)
	}
	graphicsAPILabel = "OpenGL 3.3"
	var profile, flags int32
	gl.GetIntegerv(gl.CONTEXT_PROFILE_MASK, &profile)
	gl.GetIntegerv(gl.CONTEXT_FLAGS, &flags)
	clientlog.Debugf("OpenGL context profile_mask=%#x flags=%#x", profile, flags)
	gpuBytes, drawCalls = 0, 0
	gpuCapacity = 0
	s3tc, dxt1, debugExtension := false, false, false
	clipExtension := false
	var extensionCount int32
	gl.GetIntegerv(gl.NUM_EXTENSIONS, &extensionCount)
	var extensionNames []string
	for i := int32(0); i < extensionCount; i++ {
		name := gl.GoStr(gl.GetStringi(gl.EXTENSIONS, uint32(i)))
		extensionNames = append(extensionNames, name)
		switch name {
		case "GL_ARB_clip_control":
			clipExtension = true
		case "GL_KHR_debug":
			debugExtension = true
		case "GL_EXT_texture_compression_s3tc":
			s3tc = true
		case "GL_EXT_texture_compression_dxt1":
			dxt1 = true
		case "GL_NVX_gpu_memory_info":
			var kib int32
			gl.GetIntegerv(0x9047, &kib) // GPU_MEMORY_INFO_DEDICATED_VIDMEM_NVX
			if kib > 0 {
				gpuCapacity = uint64(kib) * 1024
			}
		}
	}
	nativeClipDepth = clipExtension && gl.LoadClipControlExtension(address)
	if nativeClipDepth {
		gl.ClipControl(gl.LOWER_LEFT, gl.ZERO_TO_ONE)
	}
	var limit int32
	gl.GetIntegerv(gl.MAX_TEXTURE_BUFFER_SIZE, &limit)
	coreTextureBufferTexels = int(limit)
	skinCrowdSupported = limit >= MaxBones*4
	configureTextureFormats(s3tc, dxt1)
	log.Printf("OpenGL 3.3 renderer: native clip control=%t, texture buffer texels=%d, compressed DDS=%v", nativeClipDepth, limit, compressedDDS[1:])
	reportCapabilities(extensionNames)
	fallbackDiffuse = nil
	if debug && debugExtension && gl.LoadDebugExtension(address) {
		gl.Enable(gl.DEBUG_OUTPUT)
		gl.Enable(gl.DEBUG_OUTPUT_SYNCHRONOUS)
		gl.DebugMessageCallback(func(source, gltype, id, severity uint32, length int32, message string, _ unsafe.Pointer) {
			if severity == gl.DEBUG_SEVERITY_NOTIFICATION {
				return
			}
			log.Printf("gl debug [%#x] source=%#x type=%#x id=%d: %s", severity, source, gltype, id, message)
		}, nil)
	}
	return nil
}

func compile(name, stage string, kind uint32, src string) (uint32, error) {
	clientlog.Debugf("OpenGL compiling %q (%s shader)", name, stage)
	s := gl.CreateShader(kind)
	cs, free := gl.Strs(src + "\x00")
	gl.ShaderSource(s, 1, cs, nil)
	free()
	gl.CompileShader(s)
	var ok int32
	gl.GetShaderiv(s, gl.COMPILE_STATUS, &ok)
	if ok == gl.FALSE {
		var n int32
		gl.GetShaderiv(s, gl.INFO_LOG_LENGTH, &n)
		msg := strings.Repeat("\x00", int(n+1))
		gl.GetShaderInfoLog(s, n, nil, gl.Str(msg))
		gl.DeleteShader(s)
		return 0, fmt.Errorf("compile %q (%s shader): %s", name, stage, strings.TrimRight(msg, "\x00"))
	}
	return s, nil
}

// Program compiles and links a named vertex and fragment program.
var samplerBinding = regexp.MustCompile(`layout\(binding=([0-9]+)\) (uniform [iu]?sampler[[:alnum:]]* ([[:alnum:]_]+);)`)

func Program(name, vs, fs string) (uint32, error) {
	vs = strings.ReplaceAll(vs, "std140, binding=0", "std140")
	samplers := samplerBinding.FindAllStringSubmatch(vs+"\n"+fs, -1)
	vs = samplerBinding.ReplaceAllString(vs, "$2")
	fs = samplerBinding.ReplaceAllString(fs, "$2")
	if !nativeClipDepth {
		depth := ""
		switch name {
		case "3D scene", "skinned meshes", "skinned instancing", "skinned packed instancing", "personal terrain light", "packed map", "character shadow":
			header, body, _ := strings.Cut(vs, "\n")
			vs = header + "\nout vec2 gxNativeDepth;\n" + body
			header, body, _ = strings.Cut(fs, "\n")
			fs = header + "\nin vec2 gxNativeDepth;\n#define main gxFragmentMain\n" + body + `
#undef main
void main() {
	gxFragmentMain();
	float depth = gxNativeDepth.x / gxNativeDepth.y;
	gl_FragDepth = depth < 0.5 ? depth : gl_FragCoord.z;
}
`
			depth = "gxNativeDepth = gl_Position.zw;"
		}
		header, body, _ := strings.Cut(vs, "\n")
		vs = header + "\n#define main gxVertexMain\n" + body + `
#undef main
void main() {
	gxVertexMain();
	` + depth + `
	gl_Position.z = 2.0 * gl_Position.z - gl_Position.w;
}
`
	}
	v, err := compile(name, "vertex", gl.VERTEX_SHADER, vs)
	if err != nil {
		return 0, err
	}
	defer gl.DeleteShader(v)
	f, err := compile(name, "fragment", gl.FRAGMENT_SHADER, fs)
	if err != nil {
		return 0, err
	}
	defer gl.DeleteShader(f)
	p, err := link(name, v, f)
	if err == nil && len(samplers) != 0 {
		var previous int32
		gl.GetIntegerv(gl.CURRENT_PROGRAM, &previous)
		gl.UseProgram(p)
		for _, sampler := range samplers {
			unit, _ := strconv.Atoi(sampler[1])
			gl.Uniform1i(gl.GetUniformLocation(p, gl.Str(sampler[3]+"\x00")), int32(unit))
		}
		gl.UseProgram(uint32(previous))
	}
	return p, err
}

func link(name string, shaders ...uint32) (uint32, error) {
	p := gl.CreateProgram()
	for _, shader := range shaders {
		gl.AttachShader(p, shader)
	}
	// Write the program name before entering the driver in case it terminates the process.
	clientlog.Debugf("OpenGL linking %q", name)
	gl.LinkProgram(p)
	var ok int32
	gl.GetProgramiv(p, gl.LINK_STATUS, &ok)
	if ok == gl.FALSE {
		var n int32
		gl.GetProgramiv(p, gl.INFO_LOG_LENGTH, &n)
		msg := strings.Repeat("\x00", int(n+1))
		gl.GetProgramInfoLog(p, n, nil, gl.Str(msg))
		gl.DeleteProgram(p)
		return 0, fmt.Errorf("link %q: %s", name, strings.TrimRight(msg, "\x00"))
	}
	return p, nil
}
