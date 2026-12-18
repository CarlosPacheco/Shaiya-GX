package app

import (
	"math"
	"math/rand/v2"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/audio"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type mapAudioState struct {
	world     *world.WLD
	zoneClock float64
	targets   []audio.LoopTarget
	music     string
	riskTrack string
}

// WLD names still carry WAV extensions. The portable catalog contains OGG,
// with ambience in Sound/back; resolve existing files without duplicating assets.
func (a *App) audioPath(name string, music bool) string {
	name = path.Base(strings.ReplaceAll(name, `\`, "/"))
	name = strings.TrimSuffix(name, path.Ext(name)) + ".ogg"
	folders := []string{"Sound/", "Sound/back/", "Sound/Music/"}
	if music {
		folders = []string{"Sound/Music/", "Sound/back/", "Sound/"}
	}
	for _, folder := range folders {
		if _, ok := a.arc.Lookup(folder + name); ok {
			return folder + name
		}
	}
	return folders[0] + name
}

// Music boxes rotate around the first WLD corner (Game.exe 0x53c970).
func musicZonePosition(p render.V3, z world.MusicZone, inverse bool) render.V3 {
	yaw := float64(z.Yaw)
	if inverse {
		yaw = -yaw
	}
	sin, cos := math.Sincos(yaw)
	origin := render.V3(z.Box.Min)
	d := p.Sub(origin)
	return origin.Add(render.V3{
		float32(float64(d[0])*cos + float64(d[2])*sin), d[1],
		float32(float64(d[2])*cos - float64(d[0])*sin),
	})
}

func insideAudioBox(p render.V3, b world.Box) bool {
	for axis := range 3 {
		if p[axis] < b.Min[axis] || p[axis] > b.Max[axis] {
			return false
		}
	}
	return true
}

func worldMusicZone(w *world.WLD, listener render.V3) string {
	for _, z := range w.MusicZones {
		if insideAudioBox(musicZonePosition(listener, z, true), z.Box) {
			return layoutFileName(w.MusicAssets, z.Asset)
		}
	}
	return ""
}

// Point voices use the WLD distance as the full-volume distance. The native
// client holds their buffers within twenty times that distance (0x53cd20).
func soundEmitterRange(radius float32) float32 { return 20 * radius }

// maxSoundPan leaves the far ear at 40% for a source exactly to one side.
const maxSoundPan = .6

func mapPointSounds(out []audio.LoopTarget, w *world.WLD, listener, player, forward render.V3) []audio.LoopTarget {
	for i, e := range w.Sounds {
		center := render.V3(e.Center)
		if e.Radius <= 0 || listener.Sub(center).Len() >= soundEmitterRange(e.Radius) {
			continue
		}
		if file := layoutFileName(w.SoundAssets, e.Asset); file != "" {
			distance := max(e.Radius, player.Sub(center).Len())
			gain := e.Radius / (e.Radius + 2*(distance-e.Radius))
			direction := center.Sub(player)
			direction[1], forward[1] = 0, 0
			direction, facing := direction.Norm(), forward.Norm()
			// A 3D voice never mutes one ear, and has no side on top of its
			// source: full panning flipped hard from ear to ear in passing.
			near := min(1, player.Sub(center).Len()/e.Radius)
			pan := (direction[0]*facing[2] - direction[2]*facing[0]) * maxSoundPan * near
			out = append(out, audio.LoopTarget{File: file, Gain: float64(gain), Emitter: i + 1, Pan: pan})
		}
	}
	return out
}

// Sound boxes schedule one randomly selected clip from the first containing
// box on the five-second native check (Game.exe 0x53cab0).
func mapSoundCue(w *world.WLD, listener render.V3, choose func(int) int) string {
	for _, z := range w.SoundZones {
		if insideAudioBox(listener, z.Box) {
			if len(z.Assets) == 0 {
				return ""
			}
			return layoutFileName(w.SoundAssets, z.Assets[choose(len(z.Assets))])
		}
	}
	return ""
}

func (a *App) mapAudioListener() render.V3 {
	v := a.wv
	if a.editorPreview {
		return v.world.LayoutAudioListener(v.cameraEye)
	}
	if v.cameraReady {
		return v.cameraEye
	}
	return v.pos
}

var riskMusic = [...]string{"bgm_battle01.ogg", "bgm_battle02.ogg", "bgm_battle03.ogg"}

func (a *App) mixRiskMusic(targets []audio.LoopTarget, active bool) []audio.LoopTarget {
	m := &a.mapAudio
	if !active || !a.clientSettings().RiskSensor {
		m.riskTrack = ""
		return targets
	}
	if m.riskTrack == "" {
		var available []string
		for _, cue := range riskMusic {
			file := a.audioPath(cue, true)
			if _, ok := a.arc.Lookup(file); ok {
				available = append(available, file)
			}
		}
		if len(available) == 0 {
			return targets
		}
		m.riskTrack = available[rand.IntN(len(available))]
	}
	targets = slices.DeleteFunc(targets, func(t audio.LoopTarget) bool { return t.Music })
	return append(targets, audio.LoopTarget{File: m.riskTrack, Gain: .72, Music: true})
}

// mixDuelMusic replaces the map and risk music for the length of a duel.
func (a *App) mixDuelMusic(targets []audio.LoopTarget) []audio.LoopTarget {
	if a.arc == nil || !a.duelMusicActive() {
		return targets
	}
	file := a.audioPath("bgm_vs.ogg", true)
	if _, ok := a.arc.Lookup(file); !ok {
		return targets
	}
	targets = slices.DeleteFunc(slices.Clone(targets), func(t audio.LoopTarget) bool { return t.Music })
	return append(targets, audio.LoopTarget{File: file, Gain: .72, Music: true})
}

func (a *App) updateMapAudio() {
	m := &a.mapAudio
	var w *world.WLD
	if !a.loading.active && a.screen == screenWorld && a.wv != nil && a.wv.world != nil {
		w = a.wv.world.WLD
	}
	if m.world != w {
		a.sound.ResetMapAmbience()
		*m = mapAudioState{world: w}
	}
	if w == nil {
		return
	}
	listener := a.mapAudioListener()
	m.zoneClock += a.frameDT
	if m.zoneClock >= 5 {
		m.zoneClock = 0
		if !a.sound.AmbientCuePlaying() {
			if file := mapSoundCue(w, listener, rand.IntN); file != "" {
				a.audioError(file, a.sound.PlayAmbientCue(a.audioPath(file, false)))
			}
		}
	}
	if file := worldMusicZone(w, listener); file != "" {
		// Leaving a box does not stop a track already in progress.
		m.music = a.audioPath(file, true)
	}
	targets := mapPointSounds(m.targets[:0], w, listener, a.wv.pos, a.wv.facing)
	for i := range targets {
		targets[i].File = a.audioPath(targets[i].File, false)
	}
	m.targets = targets
	if m.music != "" {
		targets = append(targets, audio.LoopTarget{File: m.music, Music: true})
	}
	if !a.editorPreview {
		targets = a.mixRiskMusic(targets, a.state != nil && a.state.MapID == a.wv.mapID && a.enemyNearby())
		targets = a.mixDuelMusic(targets)
	}
	music := ""
	if len(targets) != 0 && targets[len(targets)-1].Music {
		music = targets[len(targets)-1].File
		targets = targets[:len(targets)-1]
	}
	loop := strings.EqualFold(path.Base(music), "bgm_vs.ogg")
	a.audioError(music, a.sound.WorldMusic(music, loop, a.frameDT))
	if a.weatherForView() == proto.WeatherRain {
		targets = append(targets, audio.LoopTarget{File: a.audioPath("Rain.wav", false), Gain: .6})
	}
	sort.SliceStable(targets, func(i, j int) bool { return targets[i].Gain > targets[j].Gain })
	a.audioError("map ambience", a.sound.Ambience(targets, a.frameDT))
}

func terrainWalkSound(w *world.WLD, x, z float32) string {
	if w == nil || w.Dungeon || x < 0 || z < 0 || x > float32(w.MapSize) || z > float32(w.MapSize) {
		return ""
	}
	side := int(w.MapSize/2) + 1
	ix, iz := min(int(x/2), side-1), min(int(z/2), side-1)
	index := iz*side + ix
	if index < 0 || index >= len(w.TextureMap) {
		return ""
	}
	layer := int(w.TextureMap[index])
	if layer >= len(w.Layers) {
		return ""
	}
	return w.Layers[layer].Sound
}
