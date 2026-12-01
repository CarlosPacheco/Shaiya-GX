// Package render draws with OpenGL 4.5 core (DSA, GLSL 450). One renderer
// per pass; states mirror the original D3D9 ones documented in
// docs/apariencia.md.
package render

import (
	"fmt"
	"log"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/go-gl/glfw/v3.4/glfw"
)

var core33 bool
var nativeClipDepth bool
var coreTextureBufferTexels int
var coreVertexAtlas bool

var graphicsAPILabel = "OpenGL --"

// GraphicsAPILabel reports the version of the initialized OpenGL context.
func GraphicsAPILabel() string { return graphicsAPILabel }

var skinIndirectSupported bool
var skinMultidrawSupported bool
var mapIndirectSupported bool
var drawParametersSupported bool
var sceneStorageSupported bool
var skinCrowdSupported bool

func configureDrawPaths(bindless, drawParameters bool, vertexBlocks, fragmentBlocks int32) {
	drawParametersSupported = drawParameters
	mapIndirectSupported = vertexBlocks >= 1 && fragmentBlocks >= 1
	sceneStorageSupported = vertexBlocks >= 4                    // scene effects and cloth
	skinCrowdSupported = vertexBlocks >= 2                       // transforms and bone palettes
	skinMultidrawSupported = drawParameters && vertexBlocks >= 3 // per-draw materials
	skinIndirectSupported = bindless && drawParametersSupported && sceneStorageSupported && fragmentBlocks >= 1
}

// Init loads GL entry points; debug installs a KHR_debug logger.
func Init(debug bool) error {
	return InitWithOptions(InitOptions{Debug: debug, Compatibility: runtime.GOOS == "darwin"})
}

// InitOptions controls diagnostics and optional OpenGL extensions.
type InitOptions struct {
	Compatibility         bool
	Debug                 bool
	DisableBindless       bool
	DisableDrawParameters bool
}

// InitWithOptions loads entry points and selects paths for the current context.
func InitWithOptions(options InitOptions) error {
	return initDevice(options, glfw.GetProcAddress)
}

func initDevice(options InitOptions, resolve func(string) unsafe.Pointer) error {
	graphicsAPILabel = "OpenGL --"
	nativeClipDepth = false
	core33 = options.Compatibility
	var missingBindless []string
	load := gl.InitWithProcAddrFunc
	if core33 {
		load = func(resolve func(string) unsafe.Pointer) error { return gl.InitCompatibility(resolve, options.Debug) }
	}
	err := load(func(name string) unsafe.Pointer {
		bindless := false
		switch name {
		case "glGetTextureHandleARB", "glIsTextureHandleResidentARB",
			"glMakeTextureHandleResidentARB", "glMakeTextureHandleNonResidentARB":
			bindless = true
		}
		if bindless && options.DisableBindless {
			return nil
		}
		address := resolve(name)
		// A driver lookup can return a failure sentinel instead of NULL.
		switch uintptr(address) {
		case 0, 1, 2, 3, ^uintptr(0):
			if bindless {
				missingBindless = append(missingBindless, name)
			}
			return nil
		}
		return address
	})
	if err != nil {
		return fmt.Errorf("load OpenGL entry points: %w", err)
	}
	var major, minor int32
	gl.GetIntegerv(gl.MAJOR_VERSION, &major)
	gl.GetIntegerv(gl.MINOR_VERSION, &minor)
	renderer := gl.GoStr(gl.GetString(gl.RENDERER))
	// Zink can return invalid vertex data from buffer textures while
	// compiling its pipelines on a cold shader cache.
	coreVertexAtlas = core33 && strings.HasPrefix(strings.ToLower(renderer), "zink")
	if coreVertexAtlas {
		log.Printf("OpenGL compatibility: using 2D vertex textures for Zink")
	}
	log.Printf("OpenGL %s, %s (vendor=%q GLSL=%q)",
		gl.GoStr(gl.GetString(gl.VERSION)), renderer,
		gl.GoStr(gl.GetString(gl.VENDOR)), gl.GoStr(gl.GetString(gl.SHADING_LANGUAGE_VERSION)))
	if core33 && (major < 3 || major == 3 && minor < 3) {
		return fmt.Errorf("OpenGL 3.3 Core is required, the driver offers %d.%d", major, minor)
	}
	if !core33 && (major < 4 || major == 4 && minor < 5) {
		return fmt.Errorf("OpenGL 4.5 is required, the driver offers %d.%d", major, minor)
	}
	graphicsAPILabel = fmt.Sprintf("OpenGL %d.%d", major, minor)
	var profile, flags int32
	gl.GetIntegerv(gl.CONTEXT_PROFILE_MASK, &profile)
	gl.GetIntegerv(gl.CONTEXT_FLAGS, &flags)
	clientlog.Debugf("OpenGL context profile_mask=%#x flags=%#x", profile, flags)
	gpuBytes, drawCalls = 0, 0
	gpuCapacity = 0
	bindless, drawParameters, s3tc, dxt1, debugExtension := false, false, false, false, false
	clipExtension := false
	var extensionCount int32
	gl.GetIntegerv(gl.NUM_EXTENSIONS, &extensionCount)
	for i := int32(0); i < extensionCount; i++ {
		switch gl.GoStr(gl.GetStringi(gl.EXTENSIONS, uint32(i))) {
		case "GL_ARB_clip_control":
			clipExtension = true
		case "GL_KHR_debug":
			debugExtension = true
		case "GL_ARB_bindless_texture":
			bindless = true
		case "GL_ARB_shader_draw_parameters":
			drawParameters = true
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
	nativeClipDepth = !core33 || clipExtension && gl.LoadClipControlExtension(resolve)
	if core33 {
		log.Printf("OpenGL compatibility depth: native clip control=%t", nativeClipDepth)
		if nativeClipDepth {
			gl.ClipControl(gl.LOWER_LEFT, gl.ZERO_TO_ONE)
		}
	}
	var vertexBlocks, fragmentBlocks int32
	if core33 {
		bindless, drawParameters = false, false
	} else {
		gl.GetIntegerv(gl.MAX_VERTEX_SHADER_STORAGE_BLOCKS, &vertexBlocks)
		gl.GetIntegerv(gl.MAX_FRAGMENT_SHADER_STORAGE_BLOCKS, &fragmentBlocks)
	}
	if bindless && len(missingBindless) > 0 {
		log.Printf("OpenGL bindless unavailable: missing commands %s", strings.Join(missingBindless, ", "))
	}
	configureDrawPaths(bindless && !options.DisableBindless && len(missingBindless) == 0, drawParameters && !options.DisableDrawParameters, vertexBlocks, fragmentBlocks)
	coreTextureBufferTexels = 0
	if core33 {
		var limit int32
		gl.GetIntegerv(gl.MAX_TEXTURE_BUFFER_SIZE, &limit)
		coreTextureBufferTexels = int(limit)
		skinCrowdSupported = limit >= MaxBones*4
	}
	configureTextureFormats(s3tc, dxt1)
	log.Printf("OpenGL paths: bindless_indirect=%t bindless_advertised=%t bindless_disabled=%t draw_parameters=%t draw_parameters_advertised=%t draw_parameters_disabled=%t terrain_multidraw=%t scene_storage=%t skin_instancing=%t vertex_ssbo_limit=%d fragment_ssbo_limit=%d compressed_dds(DXT1,DXT3,DXT5)=%v",
		skinIndirectSupported, bindless, options.DisableBindless, drawParametersSupported, drawParameters, options.DisableDrawParameters, drawParametersSupported, sceneStorageSupported, skinCrowdSupported, vertexBlocks, fragmentBlocks, compressedDDS[1:])
	fallbackDiffuse = nil
	if options.Debug && gl.DebugAvailable() && (!core33 || debugExtension) {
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
	var samplers [][]string
	if core33 {
		vs = strings.Replace(vs, "#version 450 core", "#version 330 core", 1)
		fs = strings.Replace(fs, "#version 450 core", "#version 330 core", 1)
		vs = strings.ReplaceAll(vs, "std140, binding=0", "std140")
		samplers = samplerBinding.FindAllStringSubmatch(fs, -1)
		fs = samplerBinding.ReplaceAllString(fs, "$2")
	}
	if core33 && !nativeClipDepth {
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

func computeProgram(name, src string) (uint32, error) {
	shader, err := compile(name, "compute", gl.COMPUTE_SHADER, src)
	if err != nil {
		return 0, err
	}
	defer gl.DeleteShader(shader)
	return link(name, shader)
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
