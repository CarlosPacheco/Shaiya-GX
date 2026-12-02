//go:build integration

package scene

import (
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

func TestVulkanFieldVANIWaitsForAllPoses(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("set GX_VULKAN_TEST=1 to test native Vulkan uploads")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	device, err := vulkan.Open(false)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()

	const file = "entity/vani/test.vani"
	const poseCount = 9
	poses := make([][]world.Vertex, poseCount)
	for i := range poses {
		poses[i] = []world.Vertex{
			{Pos: world.Vec3{float32(i), 0, 0}}, {Pos: world.Vec3{0, 1, 0}}, {Pos: world.Vec3{0, 0, 1}},
		}
	}
	parsed := &world.VANI{FrameCount: poseCount, FrameMilliseconds: 40,
		Meshes: []world.VANIMesh{{Faces: []world.Face{{0, 1, 2}}, Frames: poses}}}
	state := &fieldAssetState{result: &fieldAssetResult{vani: parsed}}
	stream := &fieldStream{
		assets: NewVulkanAssets(nil, device, ""),
		vanis:  make(map[string]*vaniAsset),
		loader: &fieldLoader{decodedModels: 1, pinned: make(map[fieldAssetKey]bool),
			states: map[fieldAssetKey]*fieldAssetState{{fieldVANI, file}: state}},
	}
	stream.assets.byStem = make(map[string]string)
	defer func() {
		if ready := stream.vanis[file]; ready != nil {
			ready.close()
		} else if state.vaniUpload != nil {
			state.vaniUpload.asset.close()
		}
	}()

	object := cellObject{vani: true, file: file}
	for _, want := range []int{4, 8} {
		if stream.ensureModel(object, time.Now().Add(time.Second)) || stream.vanis[file] != nil {
			t.Fatal("partially uploaded animation was published")
		}
		if got := state.vaniUpload.next; got != want {
			t.Fatalf("uploaded %d poses, want %d", got, want)
		}
	}
	if !stream.ensureModel(object, time.Now().Add(time.Second)) {
		t.Fatal("completed animation stayed pending")
	}
	asset := stream.vanis[file]
	if asset == nil || state.result != nil || stream.loader.decodedModels != 0 || stream.assets.RenderError() != nil {
		t.Fatalf("completed animation was not published cleanly: %v", stream.assets.RenderError())
	}
	asset.updatePose(.33)
	if asset.parts[0].mesh != asset.parts[0].frameMeshes[8] {
		t.Fatal("published animation did not select its final pose")
	}
}
