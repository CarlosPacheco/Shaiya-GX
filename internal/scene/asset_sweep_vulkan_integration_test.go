//go:build integration && (linux || windows)

package scene

import (
	"os"
	"runtime"
	"testing"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

func TestVulkanActorSweepReleasesSharedCloakShoulders(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("requires a Vulkan 1.3 adapter")
	}
	device, err := vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()

	indices := []uint32{0, 1, 2}
	shoulderMesh, err := render.NewVulkanSkinMesh(device, make([]render.SkinVertex, 3), indices)
	if err != nil {
		t.Fatal(err)
	}
	defer shoulderMesh.Delete()
	shoulder := &skinPart{mesh: shoulderMesh}
	newCloak := func() *cloakGeometry {
		t.Helper()
		mesh, err := render.NewVulkanMesh(device, make([]render.Vertex, 3), indices)
		if err != nil {
			t.Fatal(err)
		}
		return &cloakGeometry{shoulder: shoulder, mesh: mesh}
	}
	liveCloak := newCloak()
	defer liveCloak.mesh.Delete()
	staleCloak := newCloak()
	defer staleCloak.mesh.Delete()
	assets := Assets{
		parts:  map[string]*skinPart{"shoulder": shoulder},
		cloaks: map[string]*cloakGeometry{"live": liveCloak, "stale": staleCloak},
	}
	actor := &Character{cloak: &cloakInstance{geometry: liveCloak}}
	assets.trackActor(actor)

	if freed := assets.SweepActorResources(); freed != 1 {
		t.Fatalf("released %d entries while a cape still used the shoulder", freed)
	}
	if shoulderMesh.Count == 0 || liveCloak.mesh.Count == 0 || staleCloak.mesh.Count != 0 {
		t.Fatal("sweep did not preserve the surviving cloak and shared shoulder")
	}
	runtime.KeepAlive(actor)

	assets.liveActors = nil
	assets.ScheduleActorSweep()
	if len(assets.actorRetirement) != 2 || len(assets.parts) != 0 || len(assets.cloaks) != 0 {
		t.Fatal("retirement did not detach both unused entries")
	}
	if shoulderMesh.Count == 0 || liveCloak.mesh.Count == 0 {
		t.Fatal("scheduling destroyed meshes before their retirement budget")
	}
	if !assets.RetireActorResources() {
		t.Fatal("no scheduled retirement was processed")
	}
	for assets.RetireActorResources() {
	}
	if shoulderMesh.Count != 0 || liveCloak.mesh.Count != 0 {
		t.Fatal("retirement left dead cloak resources resident")
	}
}

func TestVulkanWorldTexturesReleaseOnLastClose(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("requires a Vulkan 1.3 adapter")
	}
	device, err := vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(device.Close)

	newTexture := func() *render.Texture {
		t.Helper()
		texture, err := render.UploadVulkanSprite(device, img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: make([]byte, 4)}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(texture.Delete)
		return texture
	}
	tile, mask, lightmap, sky := newTexture(), newTexture(), newTexture(), newTexture()
	assets := NewAssets(nil)
	assets.textures = map[string]*render.Texture{"tile": tile, "mask": mask, "lightmap": lightmap, "sky": sky}
	field := &World{
		Sections: []Section{{Lightmap: lightmap, Layers: []TerrainLayer{{Tile: tile, Mask: mask}}}},
		Sky:      &Sky{DomeTex: sky},
	}
	other := &World{Sections: []Section{{Layers: []TerrainLayer{{Tile: tile}}}}}
	field.shareAssets(assets)
	other.shareAssets(assets)
	field.Close()
	if mask.Valid() || lightmap.Valid() || sky.Valid() || !tile.Valid() {
		t.Fatal("closing a field failed to release its exclusive textures or deleted a shared tile")
	}
	other.Close()
	if tile.Valid() || len(assets.textures) != 0 {
		t.Fatal("shared terrain tile survived its last world")
	}
}
