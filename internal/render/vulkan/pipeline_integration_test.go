//go:build integration

package vulkan

import (
	"bytes"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"unsafe"

	vk "github.com/bbredesen/go-vk"
)

func TestMeshRangesMatchDirectDraws(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("set GX_VULKAN_TEST=1 to run tests on a Vulkan 1.3 adapter")
	}
	d, err := Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if d.maxIndirect < 2 {
		t.Skip("adapter does not support multi-draw indirect")
	}
	frame, err := d.NewFrame(16, 16, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	vertices := [][10]float32{{-1, -1, .5}, {1, -1, .5}, {1, 1, .5}, {-1, 1, .5}}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*meshStride)
	mesh, err := d.NewMesh(data, []uint32{0, 1, 2, 0, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	uniforms := SceneUniforms{
		Model: identity, ModelView: identity, ModelViewProjection: identity,
		Tint: [4]float32{1, 0, 0, .5}, MaterialFlags: [4]uint32{5},
	}
	raster := MeshRaster{Blend: MeshAlpha}
	clear := [4]float32{0, 0, 0, 1}
	ranges := []MeshRange{{3, 3}, {0, 3}, {3, 3}}
	capture := func(limit uint32, wantCalls int) []byte {
		t.Helper()
		d.maxIndirect = limit
		frame.Reset()
		count := frame.AddMeshRanges(mesh, uniforms, MeshMaterial{}, raster, ranges)
		if count != wantCalls {
			t.Fatalf("limit %d produced %d calls, want %d", limit, count, wantCalls)
		}
		image, err := frame.Capture(clear)
		if err != nil {
			t.Fatal(err)
		}
		return image.Pix
	}
	direct := capture(0, 3)
	if indirect := capture(2, 2); !bytes.Equal(direct, indirect) {
		t.Fatal("split indirect ranges produced different pixels from direct draws")
	}
}

func TestMeshInstancesMatchDirectDraws(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("set GX_VULKAN_TEST=1 to run tests on a Vulkan 1.3 adapter")
	}
	d, err := Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	frame, err := d.NewFrame(16, 16, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	vertices := [][10]float32{
		{-.5, -.5, .5, 0, 1}, {.5, -.5, .5, 0, 1}, {.5, .5, .5, 0, 1}, {-.5, .5, .5, 0, 1},
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*meshStride)
	mesh, err := d.NewMesh(data, []uint32{0, 1, 2, 0, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	instances := make([]MeshInstance, 3)
	for i, x := range []float32{-.5, .125, .5} {
		world, modelView, projection := identity, identity, identity
		world[12], modelView[14], projection[12] = x, float32(i), x
		instances[i] = MeshInstance{Model: world, ModelView: modelView, ModelViewProjection: projection}
	}
	clear := [4]float32{0, 0, 0, 1}
	for _, mapMaterial := range []bool{false, true} {
		raster := MeshRaster{MapMaterial: mapMaterial, Blend: MeshAlpha}
		uniforms := SceneUniforms{
			LightAmbient: [4]float32{0, -1, 0, .25}, Fog: [4]float32{.2, .3, .4},
			FogTileAlpha: [4]float32{0, 4, 0, -1}, ClipPlane: [4]float32{1, 0, 0, .6},
			MaterialFlags: [4]uint32{0, 1},
		}
		frame.Reset()
		for _, instance := range instances {
			uniforms.Model, uniforms.ModelView, uniforms.ModelViewProjection = instance.Model, instance.ModelView, instance.ModelViewProjection
			frame.AddMesh(mesh, uniforms, MeshMaterial{}, raster)
		}
		direct, err := frame.Capture(clear)
		if err != nil {
			t.Fatal(err)
		}
		frame.Reset()
		frame.AddMeshInstances(mesh, uniforms, MeshMaterial{}, raster, instances[:2])
		frame.AddMeshInstances(mesh, uniforms, MeshMaterial{}, raster, instances[2:])
		instanced, err := frame.Capture(clear)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(direct.Pix, instanced.Pix) {
			t.Fatalf("instance transforms changed the rendered pixels (map material: %t)", mapMaterial)
		}
	}
}

func TestTintedEffectInstancesPreserveBlendOrder(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("set GX_VULKAN_TEST=1 to run tests on a Vulkan 1.3 adapter")
	}
	d, err := Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if !d.SupportsInstanceColor() {
		t.Skip("adapter does not support a per-instance tint input")
	}
	frame, err := d.NewFrame(16, 16, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	vertices := [][10]float32{{-1, -1, .5}, {1, -1, .5}, {1, 1, .5}, {-1, 1, .5}}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*meshStride)
	indices := []uint32{0, 1, 2, 0, 2, 3}
	mesh, err := d.NewMesh(data, indices)
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	uniforms := SceneUniforms{Model: identity, ModelView: identity, ModelViewProjection: identity, MaterialFlags: [4]uint32{3}}
	instances := []MeshInstance{
		{Model: identity, ModelView: identity, ModelViewProjection: identity, Color: [4]float32{1, 0, 0, .625}},
		{Model: identity, ModelView: identity, ModelViewProjection: identity, Color: [4]float32{0, 1, 0, .5}},
		{Model: identity, ModelView: identity, ModelViewProjection: identity, Color: [4]float32{0, 0, 1, .375}},
	}
	raster := MeshRaster{Blend: MeshAlpha}
	clear := [4]float32{0, 0, 0, 1}
	for _, instance := range instances {
		uniforms.Tint = instance.Color
		frame.AddMesh(mesh, uniforms, MeshMaterial{}, raster)
	}
	direct, err := frame.Capture(clear)
	if err != nil {
		t.Fatal(err)
	}
	pixel := direct.NRGBAAt(6, 8)
	if pixel.R == 0 || pixel.G <= pixel.R || pixel.B <= pixel.G {
		t.Fatalf("direct draws did not produce distinguishable overlapping blends: %v", pixel)
	}
	raster.InstanceColor = true
	for _, streamed := range []bool{false, true} {
		frame.Reset()
		if streamed {
			frame.AddStreamedMeshInstances(data, indices, uniforms, MeshMaterial{}, raster, instances)
		} else {
			frame.AddMeshInstances(mesh, uniforms, MeshMaterial{}, raster, instances)
		}
		got, err := frame.Capture(clear)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(direct.Pix, got.Pix) {
			t.Fatalf("colored instances changed the blended pixels, streamed=%t", streamed)
		}
	}
}

func TestStreamedMeshesMatchDirectDraws(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("set GX_VULKAN_TEST=1 to run tests on a Vulkan 1.3 adapter")
	}
	d, err := Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	frame, err := d.NewFrame(16, 16, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	shapes := [][3][10]float32{
		{{-1, -1, .5}, {1, -1, .5}, {-1, 1, .5}},
		{{1, 1, .5}, {1, -1, .5}, {-1, 1, .5}},
	}
	indices := []uint32{0, 1, 2}
	var meshes []*Mesh
	var data [][]byte
	for i := range shapes {
		vertices := unsafe.Slice((*byte)(unsafe.Pointer(&shapes[i][0])), 3*meshStride)
		mesh, err := d.NewMesh(vertices, indices)
		if err != nil {
			t.Fatal(err)
		}
		defer mesh.Close()
		meshes = append(meshes, mesh)
		data = append(data, vertices)
	}
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	uniforms := SceneUniforms{
		Model: identity, ModelView: identity, ModelViewProjection: identity,
		Tint: [4]float32{1, 0, 0, .5}, MaterialFlags: [4]uint32{5},
	}
	raster := MeshRaster{Blend: MeshAlpha}
	clear := [4]float32{0, 0, 0, 1}
	for _, index := range []int{0, 1, 1} {
		frame.AddMesh(meshes[index], uniforms, MeshMaterial{}, raster)
	}
	direct, err := frame.Capture(clear)
	if err != nil {
		t.Fatal(err)
	}
	frame.Reset()
	frame.AddStreamedPose(data[0], indices, uniforms, MeshMaterial{}, raster)
	frame.AddMesh(meshes[1], uniforms, MeshMaterial{}, raster)
	frame.AddStreamedPose(data[1], indices, uniforms, MeshMaterial{}, raster)
	if len(frame.meshIndices) != len(indices) {
		t.Fatal("poses duplicated their shared indices")
	}
	streamed, err := frame.Capture(clear)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(direct.Pix, streamed.Pix) {
		t.Fatal("streamed geometry produced different pixels from dedicated meshes")
	}
}

func TestFragmentClipWithoutDeviceClipDistance(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("set GX_VULKAN_TEST=1 to run tests on a Vulkan 1.3 adapter")
	}
	d, err := Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	d.clip = false
	frame, err := d.NewFrame(16, 16, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	vertices := [][10]float32{{-1, -1, .5}, {1, -1, .5}, {1, 1, .5}, {-1, 1, .5}}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*meshStride)
	part, err := d.NewMesh(data, []uint32{0, 1, 2, 0, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	defer part.Close()
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	uniforms := SceneUniforms{
		Model: identity, ModelView: identity, ModelViewProjection: identity,
		ClipPlane: [4]float32{1}, Tint: [4]float32{1, 0, 0, 1}, MaterialFlags: [4]uint32{5},
	}
	for _, tc := range []struct {
		name     string
		mode     uint32
		material bool
		visible  color.NRGBA
		cloth    bool
		indirect bool
	}{
		{name: "tinted scene", mode: 5, visible: color.NRGBA{R: 255, A: 255}},
		{name: "map material", material: true, visible: color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
		{name: "instanced cloth", cloth: true, visible: color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
		{name: "indirect cloth", cloth: true, indirect: true, visible: color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.indirect && d.MapBatchLimit() < 2 {
				t.Skip("device lacks packed draw support")
			}
			frame.Reset()
			uniforms.MaterialFlags[0] = tc.mode
			raster := MeshRaster{MapMaterial: tc.material}
			if tc.cloth {
				first, pose := frame.ReserveClothPose(len(vertices))
				for i, vertex := range vertices {
					pose[i] = [4]float32{vertex[0], vertex[1], vertex[2], 1}
				}
				instances := []MeshInstance{
					{Model: identity, ModelView: identity, ModelViewProjection: identity, ClothOffset: first},
				}
				if tc.indirect {
					var packed MapGeometry
					defer packed.Close()
					placed, ok := packed.Include(part, 1<<20, 1<<20)
					if !ok {
						t.Fatal("could not pack cloak mesh")
					}
					raster.ClothInstanced = true
					frame.AddMapBatch(&packed, []MapBatchDraw{{Range: placed, Count: 1}}, instances, uniforms, raster)
				} else {
					frame.AddClothInstances(part, uniforms, MeshMaterial{}, raster, instances)
				}
			} else {
				frame.AddMesh(part, uniforms, MeshMaterial{}, raster)
			}
			img, err := frame.Capture([4]float32{0, 0, 0, 1})
			if err != nil {
				t.Fatal(err)
			}
			left, right := img.NRGBAAt(2, 8), img.NRGBAAt(13, 8)
			if left != (color.NRGBA{A: 255}) || right != tc.visible {
				t.Fatalf("plane did not clip the geometry: left %v, right %v", left, right)
			}
		})
	}
}

func TestSampledColorAndDepth(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("set GX_VULKAN_TEST=1 to run tests on a Vulkan 1.3 adapter")
	}
	d, err := Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	t.Log(d.Name())
	target, err := d.newOffscreen(8, 8)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(target.close)
	texels := []byte{
		24, 48, 72, 255, 96, 120, 144, 255,
		27, 51, 75, 255, 99, 123, 147, 255,
	}
	texture, err := d.uploadRGBA(2, 2, texels)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { texture.close(d) })
	layout, descriptor := testTextureDescriptor(t, d, texture.view)
	pipeline, err := d.newGraphicsPipeline(graphicsPipeline{
		vertex:   compileTestShader(t, "parity.vert"),
		fragment: compileTestShader(t, "parity.frag"),
		assembly: vk.PipelineInputAssemblyStateCreateInfo{Topology: vk.PRIMITIVE_TOPOLOGY_TRIANGLE_LIST},
		raster:   vk.PipelineRasterizationStateCreateInfo{LineWidth: 1},
		depth: vk.PipelineDepthStencilStateCreateInfo{
			DepthTestEnable: true, DepthWriteEnable: true, DepthCompareOp: vk.COMPARE_OP_LESS,
		},
		blend: []vk.PipelineColorBlendAttachmentState{{
			ColorWriteMask: vk.COLOR_COMPONENT_R_BIT | vk.COLOR_COMPONENT_G_BIT | vk.COLOR_COMPONENT_B_BIT | vk.COLOR_COMPONENT_A_BIT,
		}},
		colorFormats: []vk.Format{colorFormat}, depthFormat: target.depthFormat,
		samples: vk.SAMPLE_COUNT_1_BIT, layout: layout,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { vk.DestroyPipeline(d.logical, pipeline, nil) })
	image, err := target.capture([4]float32{}, func(cmd vk.CommandBuffer) {
		viewport(cmd, target.width, target.height)
		vk.CmdBindPipeline(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, pipeline)
		vk.CmdBindDescriptorSets(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, layout, 0, []vk.DescriptorSet{descriptor}, nil)
		vk.CmdDraw(cmd, 3, 1, 0, 0)
		vk.CmdDraw(cmd, 3, 1, 3, 0)
	})
	if err != nil {
		t.Fatal(err)
	}
	for y := range image.Bounds().Dy() {
		for x := range image.Bounds().Dx() {
			offset := ((1-y/4)*2 + x/4) * 4
			want := color.NRGBA{R: texels[offset], G: texels[offset+1], B: texels[offset+2], A: 255}
			if got := image.NRGBAAt(x, y); got != want {
				t.Fatalf("pixel (%d, %d) is %v, want %v", x, y, got, want)
			}
		}
	}
}

func compileTestShader(t *testing.T, name string) []byte {
	t.Helper()
	outputPath := filepath.Join(t.TempDir(), name+".spv")
	cmd := exec.Command("glslc", "--target-env=vulkan1.3", "-o", outputPath, filepath.Join("testdata", name))
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile %s: %v\n%s", name, err, output)
	}
	code, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	return code
}

func testTextureDescriptor(t *testing.T, d *Device, view vk.ImageView) (vk.PipelineLayout, vk.DescriptorSet) {
	t.Helper()
	const kind = vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER
	sampler, err := vk.CreateSampler(d.logical, &vk.SamplerCreateInfo{
		AddressModeU: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
		AddressModeV: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
		AddressModeW: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { vk.DestroySampler(d.logical, sampler, nil) })
	setLayout, err := vk.CreateDescriptorSetLayout(d.logical, &vk.DescriptorSetLayoutCreateInfo{
		PBindings: []vk.DescriptorSetLayoutBinding{{
			DescriptorType: kind, DescriptorCount: 1, StageFlags: vk.SHADER_STAGE_FRAGMENT_BIT,
		}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { vk.DestroyDescriptorSetLayout(d.logical, setLayout, nil) })
	layout, err := vk.CreatePipelineLayout(d.logical, &vk.PipelineLayoutCreateInfo{
		PSetLayouts: []vk.DescriptorSetLayout{setLayout},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { vk.DestroyPipelineLayout(d.logical, layout, nil) })
	pool, err := vk.CreateDescriptorPool(d.logical, &vk.DescriptorPoolCreateInfo{
		MaxSets: 1, PPoolSizes: []vk.DescriptorPoolSize{{Typ: kind, DescriptorCount: 1}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { vk.DestroyDescriptorPool(d.logical, pool, nil) })
	sets, err := vk.AllocateDescriptorSets(d.logical, &vk.DescriptorSetAllocateInfo{
		DescriptorPool: pool, PSetLayouts: []vk.DescriptorSetLayout{setLayout},
	})
	if err != nil {
		t.Fatal(err)
	}
	vk.UpdateDescriptorSets(d.logical, []vk.WriteDescriptorSet{{
		DstSet: sets[0], DescriptorType: kind,
		PImageInfo: []vk.DescriptorImageInfo{{
			Sampler: sampler, ImageView: view, ImageLayout: vk.IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL,
		}},
	}}, nil)
	return layout, sets[0]
}
