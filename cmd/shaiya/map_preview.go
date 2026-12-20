//go:build !darwin

package main

import (
	"archive/zip"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func runMapPreview(data, draft, stem string, width, height int, validation bool, embedded bool, parent uintptr) error {
	if parent != 0 && !embedded {
		return fmt.Errorf("map-parent requires map-embed")
	}
	if stem == "" {
		stem = strings.TrimSuffix(filepath.Base(draft), filepath.Ext(draft))
	}
	if stem == "." || stem == ".." || strings.ContainsAny(stem, "/\\:\x00") {
		return fmt.Errorf("invalid map asset stem %q", stem)
	}
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		return err
	}
	defer arc.Close()
	if embedded {
		prepareMapEmbedding()
	}
	window, err := platform.OpenVulkanWindow(platform.Config{
		Title: "GX Studio — " + stem + " · WASD / Q E · Right-drag · Home to reset",
		Width: width, Height: height, Hidden: parent != 0,
	})
	if err != nil {
		return err
	}
	defer window.Close()
	fit := func() {}
	if parent != 0 {
		fit, err = attachMapParent(window, parent)
		if err != nil {
			return err
		}
	}
	if embedded {
		id := mapWindowID(window)
		if id == 0 {
			return fmt.Errorf("native map embedding is unavailable")
		}
		fmt.Printf("GX_STUDIO_WINDOW %d\n", id)
	}
	presentation, err := vulkan.OpenWindow(window.Window, validation)
	if err != nil {
		return err
	}
	defer presentation.Close()
	device := presentation.Device()
	device.EnableTextureBatches()
	frame, err := device.NewFrame(uint32(width), uint32(height), false)
	if err != nil {
		return err
	}
	defer frame.Close()
	view, err := app.New(app.Config{Volume: .18, VulkanFrame: frame}, arc)
	if err != nil {
		return err
	}
	defer view.Close()
	var eye, home render.V3
	var loaded os.FileInfo
	reload := func() error {
		info, err := os.Stat(draft)
		if err != nil {
			return err
		}
		first := loaded == nil
		if !first && os.SameFile(loaded, info) && loaded.ModTime().Equal(info.ModTime()) && loaded.Size() == info.Size() {
			return nil
		}
		raw, masks, err := readMapDraft(draft)
		if err != nil {
			return err
		}
		start, err := view.LoadWorldLayout(stem, raw, masks)
		loaded = info
		if err != nil {
			return err
		}
		log.Printf("map preview loaded %s (%d bytes)", stem, len(raw))
		if first {
			eye, home = start, start
		}
		return nil
	}
	if err := reload(); err != nil {
		return err
	}
	yaw, pitch := 0.0, -0.3
	var mouseX, mouseY float64
	var lastWidth, lastHeight int
	var looking, picking, undo, redo, escape bool
	var nextReload, nextToolsCheck, nextDraftCheck, lastStroke time.Time
	var portalLo, portalHi render.V3
	var portalMode, portalToken int
	var objectAnchor render.V3
	var objectPoints []render.V3
	var objectCount int
	var objectRadius float64
	var objectHeight float32
	var objectStagger bool
	var placement placementAdjustment
	objectPointsReady := false
	var effectForward, effectUp render.V3
	effectReady := false
	var actorProfile os.FileInfo
	var brushing bool
	var brushKind int
	brushRadius := float32(32)
	toolKind := 0
	var viewProfile, toolsProfile, jumpProfile string
	lastReported := render.V3{float32(math.Inf(1)), 0, 0}
	cameraInput := glfwCameraInput(window)
	if embedded {
		cameraInput = embeddedCameraInput(window)
	}
	last := time.Now()
	for window.Poll() {
		input := cameraInput()
		down := input.cancel || window.GetKey(glfw.KeyEscape) == glfw.Press
		if down && !escape {
			if portalMode >= 2 && (toolKind == 10 || app.IsLayoutObjectTool(toolKind)) {
				fmt.Printf("GX_STUDIO_ASSET_CANCEL %d %d\n", toolKind, portalToken)
				portalMode = 0
				placement = placementAdjustment{}
			} else {
				if !embedded {
					break
				}
				fmt.Println("GX_STUDIO_FINISH")
			}
		}
		escape = down
		ctrl := window.GetKey(glfw.KeyLeftControl) == glfw.Press || window.GetKey(glfw.KeyRightControl) == glfw.Press
		shift := window.GetKey(glfw.KeyLeftShift) == glfw.Press || window.GetKey(glfw.KeyRightShift) == glfw.Press
		z := ctrl && window.GetKey(glfw.KeyZ) == glfw.Press
		redoDown := ctrl && window.GetKey(glfw.KeyY) == glfw.Press
		if (z && !undo) || (redoDown && !redo) {
			if redoDown || shift {
				fmt.Println("GX_STUDIO_REDO")
			} else {
				fmt.Println("GX_STUDIO_UNDO")
			}
		}
		undo, redo = z, redoDown
		now := time.Now()
		dt := min(now.Sub(last).Seconds(), .1)
		last = now
		if now.After(nextReload) {
			fit()
			nextReload = now.Add(80 * time.Millisecond)
			if raw, err := os.ReadFile(filepath.Join(filepath.Dir(draft), "view")); err == nil && string(raw) != viewProfile {
				var distance, glow, brightness, reflections int
				if n, _ := fmt.Sscan(string(raw), &distance, &glow, &brightness, &reflections); n == 4 {
					view.SetWorldLayoutView(distance, glow, brightness, reflections == 1)
					viewProfile = string(raw)
				}
			}
			if raw, err := os.ReadFile(filepath.Join(filepath.Dir(draft), "jump")); err == nil && string(raw) != jumpProfile {
				var id int
				var target render.V3
				if n, _ := fmt.Sscan(string(raw), &id, &target[0], &target[1], &target[2]); n == 4 &&
					math.Abs(float64(target[0])) < 1e6 && math.Abs(float64(target[1])) < 1e6 && math.Abs(float64(target[2])) < 1e6 {
					eye = target.Add(render.V3{0, 1.65, 0})
					jumpProfile = string(raw)
				}
			}
			pos := view.WorldLayoutAudioPosition(eye)
			if pos != lastReported {
				fmt.Printf("GX_STUDIO_LISTENER %.3f %.3f %.3f\n", pos[0], pos[1], pos[2])
				lastReported = pos
			}
		}
		if now.After(nextToolsCheck) {
			nextToolsCheck = now.Add(24 * time.Millisecond)
			if raw, err := os.ReadFile(filepath.Join(filepath.Dir(draft), "tools")); err == nil && string(raw) != toolsProfile {
				var sound, music, kind, index int
				var radius float32
				var mode, token int
				var lo, hi, forward, up render.V3
				var library string
				var sequence, stagger int
				var modelName, animationName string
				n, _ := fmt.Sscan(string(raw), &sound, &music, &kind, &index, &radius, &mode, &token,
					&lo[0], &lo[1], &lo[2], &hi[0], &hi[1], &hi[2], &library, &sequence,
					&forward[0], &forward[1], &forward[2], &up[0], &up[1], &up[2], &modelName, &stagger, &animationName)
				if n >= 5 {
					view.SetWorldLayoutTools(sound == 1, music == 1, kind, index)
					if kind != toolKind {
						actorProfile = nil
					}
					if kind != toolKind || token != portalToken || mode != portalMode {
						placement = placementAdjustment{}
					}
					toolKind, brushRadius = kind, max(2, min(radius, 256))
					portalMode = 0
					objectPointsReady = false
					if kind >= 6 && kind <= 18 && n >= 13 && (mode == 1 || mode == 2 || mode == 3 && kind == 7 || mode == 4 && kind == 8) &&
						lo[0] < hi[0] && lo[1] < hi[1] && lo[2] < hi[2] {
						portalMode, portalToken, portalLo, portalHi = mode, token, lo, hi
					}
					if app.IsLayoutObjectTool(kind) && mode == 5 && (n == 23 || kind == 17 && n == 24) && sequence >= 1 && sequence <= 128 {
						if radius, err := strconv.ParseFloat(library, 64); err == nil && radius >= .5 && radius <= 100 {
							portalMode, portalToken = mode, token
							objectCount, objectRadius, objectStagger = sequence, radius, stagger != 0 && sequence > 1
							effectForward, effectUp = forward, up
							name, err := hex.DecodeString(modelName)
							if err != nil {
								name = nil
							}
							animation, _ := hex.DecodeString(animationName)
							if err := view.LoadLayoutObjectPreview(kind, string(name), string(animation)); err != nil {
								log.Printf("object preview: %v", err)
							}
						}
					} else {
						_ = view.LoadLayoutObjectPreview(0, "", "")
					}
					effectReady = false
					if kind == 10 && portalMode == 2 && n == 21 && sequence >= 0 {
						if err := view.LoadLayoutEffectPreview(library, sequence); err != nil {
							fmt.Printf("GX_STUDIO_EFFECT_ERROR %d %v\n", token, err)
						} else {
							effectReady, effectForward, effectUp = true, forward, up
						}
					} else {
						_ = view.LoadLayoutEffectPreview("", -1)
					}
					toolsProfile = string(raw)
				}
			}
			if toolKind >= 7 && toolKind <= 9 {
				path := filepath.Join(filepath.Dir(draft), "actors")
				if info, err := os.Stat(path); err == nil && (actorProfile == nil || !os.SameFile(info, actorProfile) ||
					!info.ModTime().Equal(actorProfile.ModTime()) || info.Size() != actorProfile.Size()) {
					if raw, err := os.ReadFile(path); err == nil {
						if err := view.LoadLayoutActors(raw); err != nil {
							log.Printf("preview actors: %v", err)
						}
						actorProfile = info
					}
				}
			}
		}
		if now.After(nextDraftCheck) {
			interval := 80 * time.Millisecond
			if toolKind == 5 || toolKind == 19 {
				interval = 16 * time.Millisecond
			}
			nextDraftCheck = now.Add(interval)
			if err := reload(); err != nil {
				log.Printf("reload WLD: %v", err)
			}
		}
		if portalMode < 2 {
			view.SetPortalPreview(portalLo, portalHi, portalMode == 1)
		}
		view.PlaceLayoutEffectPreview(render.V3{}, effectForward, effectUp, false)
		view.SetLayoutObjectPoints(nil)
		view.SetLayoutObjectTransforms(nil, effectForward, effectUp, 0, false)
		if portalMode >= 2 && (toolKind == 10 || app.IsLayoutObjectTool(toolKind)) {
			placement.update(input.placement, dt)
		}
		w, h := window.GetFramebufferSize()
		if input.look && looking && w == lastWidth && h == lastHeight {
			dx, dy := input.x-mouseX, input.y-mouseY
			// Ignore jumps when the OS or window compositor relocates the pointer.
			if math.Abs(dx) <= 160 && math.Abs(dy) <= 160 {
				yaw += dx * .004
				pitch = max(-1.54, min(1.54, pitch-dy*.004))
			}
		}
		mouseX, mouseY, looking = input.x, input.y, input.look
		lastWidth, lastHeight = w, h
		if input.keys&(1<<6) != 0 {
			eye, yaw, pitch = home, 0, -.3
		}
		forward := render.V3{float32(math.Sin(yaw)), 0, float32(math.Cos(yaw))}
		right := render.V3{forward[2], 0, -forward[0]}
		direction := forward.Scale(float32(math.Cos(pitch)))
		direction[1] = float32(math.Sin(pitch))
		var motion render.V3
		for i := range 6 {
			if input.keys&(1<<i) != 0 {
				axis := [...]render.V3{direction, direction.Scale(-1), right, right.Scale(-1), {0, 1, 0}, {0, -1, 0}}[i]
				motion = motion.Add(axis)
			}
		}
		eye = view.MoveWorldLayoutCamera(eye, motion.Norm().Scale(float32(168*dt)))
		if brushing && (toolKind != brushKind || !input.inside || input.look) {
			fmt.Println("GX_STUDIO_BRUSH_END")
			brushing = false
		}
		if w > 0 && h > 0 {
			ww, wh := window.GetSize()
			if ww > 0 && wh > 0 {
				nx, ny := 2*input.x/float64(ww)-1, 1-2*input.y/float64(wh)
				if portalMode >= 2 {
					var point render.V3
					var hit bool
					if input.inside && !input.look {
						point, hit = view.PortalPlacementPoint(eye, direction, nx, ny, w, h)
					}
					if portalMode == 5 {
						view.SetPortalPreview(portalLo, portalHi, false)
						if hit {
							height := float32(placement.height)
							if !objectPointsReady || objectAnchor != point || objectHeight != height {
								objectAnchor, objectHeight, objectPointsReady = point, height, true
								objectPoints = view.LayoutObjectPoints(objectPoints, point, objectCount, objectRadius, height)
							}
							view.SetLayoutObjectPoints(objectPoints)
							view.SetLayoutObjectTransforms(objectPoints, effectForward, effectUp, placement.yaw, objectStagger)
							if input.pick && !picking {
								if len(objectPoints) == objectCount {
									var line strings.Builder
									fmt.Fprintf(&line, "GX_STUDIO_OBJECT_POINTS %d %d", toolKind, portalToken)
									for i, p := range objectPoints {
										fmt.Fprintf(&line, " %.4f %.4f %.4f %.4f", p[0], p[1], p[2],
											app.LayoutPlacementYaw(i, placement.yaw, objectStagger))
									}
									fmt.Println(line.String())
								} else {
									fmt.Printf("GX_STUDIO_OBJECT_EDGE %d %d\n", toolKind, portalToken)
								}
							}
						}
					} else if hit {
						if toolKind == 10 {
							point[1] += float32(placement.height)
						}
						anchorY := portalLo[1]
						if toolKind == 9 {
							anchorY = (portalLo[1] + portalHi[1]) / 2
						}
						shift := point.Sub(render.V3{(portalLo[0] + portalHi[0]) / 2, anchorY, (portalLo[2] + portalHi[2]) / 2})
						lo, hi := portalLo.Add(shift), portalHi.Add(shift)
						if portalMode == 3 {
							for axis := range 3 {
								lo[axis], hi[axis] = min(portalLo[axis], point[axis]), max(portalLo[axis], point[axis])
							}
							hi[1] = max(lo[1]+2, hi[1])
						}
						view.SetPortalPreview(lo, hi, true)
						if toolKind == 10 && effectReady {
							view.PlaceLayoutEffectPreview(point, app.RotateLayoutYaw(effectForward, placement.yaw),
								app.RotateLayoutYaw(effectUp, placement.yaw), true)
						}
						if input.pick && !picking && (toolKind != 10 || effectReady || portalToken < 0) {
							if toolKind == 6 {
								fmt.Printf("GX_STUDIO_PORTAL_POINT %d %.4f %.4f %.4f\n", portalToken, point[0], point[1], point[2])
							} else if toolKind == 10 {
								fmt.Printf("GX_STUDIO_EFFECT_POINT %d %.4f %.4f %.4f %.4f\n", portalToken, point[0], point[1], point[2], placement.yaw)
							} else {
								fmt.Printf("GX_STUDIO_SURFACE_POINT %d %d %.4f %.4f %.4f\n", toolKind, portalToken, point[0], point[1], point[2])
							}
						}
					} else {
						view.SetPortalPreview(portalLo, portalHi, false)
					}
				} else if toolKind == 5 || toolKind == 19 {
					var point render.V3
					hit := false
					if input.inside && !input.look {
						point, hit = view.TerrainBrushPoint(eye, direction, nx, ny, w, h)
					}
					view.SetTerrainBrush(point, brushRadius, hit && input.inside && !input.look)
					now := time.Now()
					if hit && (input.pick || brushing) && (!brushing || !input.pick || now.Sub(lastStroke) >= 32*time.Millisecond) {
						elapsed := min(now.Sub(lastStroke).Seconds(), .1)
						if !brushing {
							fmt.Println("GX_STUDIO_BRUSH_START")
							elapsed = .1
						}
						fmt.Printf("GX_STUDIO_BRUSH %.3f %.3f %.5f\n", point[0], point[2], elapsed)
						brushing, lastStroke, brushKind = true, now, toolKind
					}
					if brushing && (!input.pick || !hit) {
						fmt.Println("GX_STUDIO_BRUSH_END")
						brushing = false
					}
				} else if input.pick && !picking && !input.look {
					if index, active := view.PickWorldLayoutRegion(eye, direction, nx, ny, w, h); active {
						if index >= 0 {
							fmt.Printf("GX_STUDIO_REGION %d\n", index)
						}
					} else if sx, sz, ok := view.PickWorldLayoutTerrain(eye, direction, nx, ny, w, h); ok {
						fmt.Printf("GX_STUDIO_TERRAIN %d %d\n", sx, sz)
					}
				}
			}
			if err := frame.Resize(w, h); err != nil {
				return err
			}
			view.DrawWorldLayout(eye, direction, w, h, dt)
			if _, err := presentation.PresentFrame(w, h, frame, vulkanClear); err != nil {
				return err
			}
		} else {
			glfw.WaitEventsTimeout(.05)
		}
		picking = input.pick
	}
	return nil
}

var cameraKeys = [...]glfw.Key{glfw.KeyW, glfw.KeyS, glfw.KeyD, glfw.KeyA, glfw.KeyE, glfw.KeyQ, glfw.KeyHome}

type cameraState struct {
	keys               uint32
	placement          uint8
	cancel             bool
	x, y               float64
	look, pick, inside bool
}

func glfwCameraInput(window *platform.Window) func() cameraState {
	return func() cameraState {
		if window.GetAttrib(glfw.Focused) != glfw.True || window.GetAttrib(glfw.Hovered) != glfw.True {
			return cameraState{}
		}
		x, y := window.GetCursorPos()
		state := cameraState{
			x: x, y: y, inside: true,
			look: window.GetMouseButton(glfw.MouseButtonRight) == glfw.Press,
			pick: window.GetMouseButton(glfw.MouseButtonLeft) == glfw.Press,
		}
		if window.GetKey(glfw.KeyLeftControl) != glfw.Press && window.GetKey(glfw.KeyRightControl) != glfw.Press {
			for i, key := range [...]glfw.Key{glfw.Key1, glfw.Key2, glfw.Key3, glfw.Key4} {
				if window.GetKey(key) == glfw.Press {
					state.placement |= 1 << i
				}
			}
			for i, key := range cameraKeys {
				if window.GetKey(key) == glfw.Press {
					state.keys |= 1 << i
				}
			}
		}
		return state
	}
}

// A draft bundle publishes the WLD and its mask overrides in one rename.
func readMapDraft(file string) ([]byte, map[string][]byte, error) {
	if !strings.EqualFold(filepath.Ext(file), ".zip") {
		raw, err := os.ReadFile(file)
		return raw, nil, err
	}
	r, err := zip.OpenReader(file)
	if err != nil {
		return nil, nil, err
	}
	defer r.Close()
	if len(r.File) > 37 {
		return nil, nil, fmt.Errorf("too many files in map draft")
	}
	var layout []byte
	masks := make(map[string][]byte, len(r.File))
	for _, member := range r.File {
		name := strings.ToLower(member.Name)
		limit := int64(16 << 20)
		if name == "map.wld" {
			limit = 128 << 20
		} else if filepath.Base(name) != name || filepath.Ext(name) != ".dds" {
			return nil, nil, fmt.Errorf("invalid map draft entry: %s", member.Name)
		}
		if member.UncompressedSize64 > uint64(limit) {
			return nil, nil, fmt.Errorf("oversize map draft entry: %s", member.Name)
		}
		entry, err := member.Open()
		if err != nil {
			return nil, nil, err
		}
		raw, err := io.ReadAll(io.LimitReader(entry, limit+1))
		entry.Close()
		if err != nil {
			return nil, nil, err
		}
		if int64(len(raw)) > limit {
			return nil, nil, fmt.Errorf("oversize map draft entry: %s", member.Name)
		}
		if name == "map.wld" {
			layout = raw
		} else {
			masks[name] = raw
		}
	}
	if layout == nil {
		return nil, nil, fmt.Errorf("map draft has no WLD")
	}
	return layout, masks, nil
}
