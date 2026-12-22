package audio

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/oto/v3"
)

type entry struct {
	pcm  []byte
	used uint64
}
type voice struct {
	player *oto.Player
	gain   float64
}
type Engine struct {
	context                          *oto.Context
	ready                            <-chan struct{}
	read                             func(string) ([]byte, error)
	cache                            map[string]entry
	failed                           map[string]error
	cacheBytes                       int
	longKey                          string
	clock                            uint64
	voices                           []voice
	loops                            map[string]*ambientVoice
	pending                          map[string]chan decodedAudio
	music                            *oto.Player
	musicName                        string
	musicFade                        float64
	musicLoading                     string
	musicLoadingCh                   chan decodedAudio
	musicLoop                        bool
	ambientCue                       *oto.Player
	volume                           float64
	suspended                        bool
	musicMix, effectsMix, ambientMix float64
}

// New creates the process's single audio context. Asset loading stays lazy.
func New(read func(string) ([]byte, error), volume float64) (*Engine, error) {
	c, ready, err := oto.NewContext(&oto.NewContextOptions{SampleRate: SampleRate, ChannelCount: 2, Format: oto.FormatSignedInt16LE, BufferSize: 100 * time.Millisecond})
	if err != nil {
		return nil, err
	}
	e := &Engine{context: c, ready: ready, read: read, cache: map[string]entry{}, failed: map[string]error{}, musicMix: 1, effectsMix: 1, ambientMix: 1}
	e.SetVolume(volume)
	return e, nil
}
func (e *Engine) SetVolume(volume float64) {
	if math.IsNaN(volume) {
		volume = 0
	}
	e.volume = math.Max(0, math.Min(1, volume))
	if e.music == nil && e.volume > 0 {
		e.musicName = ""
	}
	for _, v := range e.voices {
		v.player.SetVolume(e.volume * e.effectsMix * v.gain)
	}
	for _, v := range e.loops {
		mix := e.ambientMix
		if v.music {
			mix = e.musicMix
		}
		v.player.SetVolume(e.volume * mix * v.gain)
	}
	if e.music != nil {
		e.music.SetVolume(e.musicVolume())
	}
	if e.ambientCue != nil {
		e.ambientCue.SetVolume(e.volume * e.ambientMix * .178)
	}
}

// SetSuspended pauses continuous tracks and discards one-shots from the hidden window.
func (e *Engine) SetSuspended(suspended bool) {
	if e.suspended == suspended {
		return
	}
	e.suspended = suspended
	if suspended {
		for _, v := range e.voices {
			v.player.PauseAndStopReading()
		}
		clear(e.voices)
		e.voices = e.voices[:0]
		if e.ambientCue != nil {
			e.ambientCue.PauseAndStopReading()
			e.ambientCue = nil
		}
	}
	if e.music != nil {
		e.setTrackPlaying(e.music)
	}
	for _, v := range e.loops {
		e.setTrackPlaying(v.player)
	}
}

func (e *Engine) setTrackPlaying(player *oto.Player) {
	if e.suspended {
		player.PauseAndStopReading()
	} else {
		player.Play()
	}
}

// SetMix changes the native music/effect channels, including active voices.
func (e *Engine) SetMix(music, effects, ambient float64) {
	if math.IsNaN(music) || math.IsNaN(effects) || math.IsNaN(ambient) {
		return
	}
	e.musicMix, e.effectsMix = math.Max(0, math.Min(1, music)), math.Max(0, math.Min(1, effects))
	e.ambientMix = math.Max(0, math.Min(1, ambient))
	e.SetVolume(e.volume)
}
func (e *Engine) readyNow() bool {
	select {
	case <-e.ready:
		return true
	default:
		return false
	}
}
func (e *Engine) pcm(file string) ([]byte, error) {
	key := strings.ToLower(file)
	if err := e.failed[key]; err != nil {
		return nil, err
	}
	e.clock++
	if hit, ok := e.cache[key]; ok {
		hit.used = e.clock
		e.cache[key] = hit
		return hit.pcm, nil
	}
	raw, err := e.read(file)
	if err != nil {
		e.failed[key] = err
		return nil, err
	}
	pcm, err := DecodeOGG(raw)
	if err != nil {
		err = fmt.Errorf("%s: %w", file, err)
		e.failed[key] = err
		return nil, err
	}
	e.rememberPCM(key, pcm)
	return pcm, nil
}

// rememberPCM keeps decoded audio within a budget. A track longer than the
// whole budget is kept on its own, outside it: only the latest one, so it can
// play without evicting every other sound.
func (e *Engine) rememberPCM(key string, pcm []byte) {
	const limit = 32 << 20
	if len(pcm) > limit {
		delete(e.cache, e.longKey)
		e.clock++
		e.longKey = key
		e.cache[key] = entry{pcm: pcm, used: e.clock}
		return
	}
	if old, ok := e.cache[key]; ok {
		e.cacheBytes -= len(old.pcm)
		delete(e.cache, key)
	}
	for e.cacheBytes+len(pcm) > limit {
		oldest := ""
		stamp := ^uint64(0)
		for k, v := range e.cache {
			if v.used < stamp && k != e.longKey {
				oldest, stamp = k, v.used
			}
		}
		e.cacheBytes -= len(e.cache[oldest].pcm)
		delete(e.cache, oldest)
	}
	e.clock++
	e.cache[key] = entry{pcm: pcm, used: e.clock}
	e.cacheBytes += len(pcm)
}
func (e *Engine) Play(file string, gain float64) error { return e.play(file, gain, false) }

// PlayCue is for a one-off the player must hear, such as a level up: with
// every voice busy it takes the oldest one instead of being dropped.
func (e *Engine) PlayCue(file string, gain float64) error { return e.play(file, gain, true) }

func (e *Engine) play(file string, gain float64, cue bool) error {
	if e.suspended || !e.readyNow() || e.volume == 0 || e.effectsMix == 0 {
		return nil
	}
	if math.IsNaN(gain) {
		return fmt.Errorf("audio: invalid gain")
	}
	if err := e.Update(); err != nil {
		return err
	}
	if len(e.voices) >= 24 && !cue {
		return nil
	}
	pcm, err := e.pcm(file)
	if err != nil {
		return err
	}
	if len(pcm) > 4<<20 {
		return fmt.Errorf("audio: effect exceeds 4 MiB")
	}
	gain = math.Max(0, math.Min(1, gain))
	p := e.context.NewPlayer(bytes.NewReader(pcm))
	p.SetVolume(e.volume * e.effectsMix * gain)
	p.Play()
	if len(e.voices) >= 24 {
		e.voices[0].player.Pause()
		e.voices = e.voices[1:]
	}
	e.voices = append(e.voices, voice{p, gain})
	return nil
}

var (
	prewarmMu sync.Mutex
	prewarmed = map[string]chan decodedAudio{}
)

// Prewarm starts decoding a track before any Engine exists, so it overlaps
// window and renderer start-up instead of stalling the first frame (the login
// theme takes ~190 ms to decode). The first Music call for the file adopts it.
func Prewarm(read func(string) ([]byte, error), file string) {
	key := strings.ToLower(file)
	prewarmMu.Lock()
	defer prewarmMu.Unlock()
	if prewarmed[key] != nil {
		return
	}
	ch := make(chan decodedAudio, 1)
	prewarmed[key] = ch
	go func() {
		raw, err := read(file)
		var pcm []byte
		if err == nil {
			pcm, err = DecodeOGG(raw)
		}
		if err != nil {
			err = fmt.Errorf("%s: %w", file, err)
		}
		ch <- decodedAudio{pcm, err}
	}()
}

// takePrewarmed moves a finished (or still running) prewarm into the cache.
func (e *Engine) takePrewarmed(key string) {
	prewarmMu.Lock()
	ch := prewarmed[key]
	delete(prewarmed, key)
	prewarmMu.Unlock()
	if ch == nil {
		return
	}
	if result := <-ch; result.err != nil {
		e.failed[key] = result.err
	} else {
		e.rememberPCM(key, result.pcm)
	}
}

func (e *Engine) Music(file string) error {
	e.musicFade = 0
	if err := e.pollMusicDecode(); err != nil {
		return err
	}
	if e.musicName == file {
		return e.playSelectedMusic()
	}
	return e.playMusic(file, true)
}

func (e *Engine) musicVolume() float64 {
	return e.volume * e.musicMix * .4 * math.Pow(10, -e.musicFade/3*2.5)
}

// WorldMusic serializes map tracks through the native three-second fade.
// A finished one-shot is kept as the selected name until the map asks for
// a different track, so standing in its zone does not restart it.
func (e *Engine) WorldMusic(file string, loop bool, dt float64) error {
	if err := e.pollMusicDecode(); err != nil {
		return err
	}
	if e.musicName == file {
		if e.musicFade != 0 && e.music != nil {
			e.musicFade = 0
			e.music.SetVolume(e.musicVolume())
		}
		return e.playSelectedMusic()
	}
	if e.music != nil && !e.suspended && e.music.IsPlaying() {
		e.musicFade += max(0, dt)
		if e.musicFade < 3 {
			e.music.SetVolume(e.musicVolume())
			// Decode the upcoming track during the fade instead of on the
			// frame the zone change starts it.
			e.prefetchMusic(file)
			return nil
		}
	}
	e.musicFade = 0
	return e.playMusic(file, loop)
}

func (e *Engine) playMusic(file string, loop bool) error {
	if !e.readyNow() || e.musicName == file {
		return nil
	}
	e.musicName = file
	e.musicLoop = loop
	if e.music != nil {
		p := e.music
		p.PauseAndStopReading()
		e.music = nil
		if err := p.Err(); err != nil {
			return err
		}
	}
	if file == "" || e.volume == 0 {
		e.musicLoading, e.musicLoadingCh = "", nil
		return nil
	}
	e.takePrewarmed(strings.ToLower(file))
	key := strings.ToLower(file)
	if err := e.failed[key]; err != nil {
		return err
	}
	if _, ok := e.cache[key]; !ok && e.musicLoading != file {
		e.startMusicDecode(file)
	}
	return e.playSelectedMusic()
}

// startMusicDecode reads and decodes a track off the main thread. Only the
// latest request is kept; an abandoned request's buffered result is dropped.
func (e *Engine) startMusicDecode(file string) {
	ch := make(chan decodedAudio, 1)
	e.musicLoading, e.musicLoadingCh = file, ch
	read := e.read
	go func() {
		raw, err := read(file)
		var pcm []byte
		if err == nil {
			pcm, err = DecodeOGG(raw)
		}
		if err != nil {
			err = fmt.Errorf("%s: %w", file, err)
		}
		ch <- decodedAudio{pcm, err}
	}()
}

// pollMusicDecode caches a finished track decode. A failure of the selected
// track is reported once; later calls simply leave the slot silent.
func (e *Engine) pollMusicDecode() error {
	if e.musicLoadingCh == nil {
		return nil
	}
	select {
	case result := <-e.musicLoadingCh:
		file := e.musicLoading
		e.musicLoading, e.musicLoadingCh = "", nil
		key := strings.ToLower(file)
		if result.err != nil {
			e.failed[key] = result.err
			if e.musicName == file {
				return result.err
			}
			return nil
		}
		e.rememberPCM(key, result.pcm)
	default:
	}
	return nil
}

// prefetchMusic starts decoding an upcoming track while the outgoing track
// fades, so the switch starts from the PCM cache instead of blocking.
func (e *Engine) prefetchMusic(file string) {
	if file == "" || e.volume == 0 || !e.readyNow() {
		return
	}
	key := strings.ToLower(file)
	if e.failed[key] != nil {
		return
	}
	if _, ok := e.cache[key]; ok {
		return
	}
	if e.musicLoading == file && e.musicLoadingCh != nil {
		return
	}
	e.startMusicDecode(file)
}

func (e *Engine) playSelectedMusic() error {
	if e.music != nil || e.musicName == "" || e.volume == 0 || !e.readyNow() {
		return nil
	}
	key := strings.ToLower(e.musicName)
	if e.failed[key] != nil {
		return nil
	}
	if hit, ok := e.cache[key]; ok {
		e.clock++
		hit.used = e.clock
		e.cache[key] = hit
		var source io.Reader = bytes.NewReader(hit.pcm)
		if e.musicLoop {
			source = &loopReader{pcm: hit.pcm}
		}
		e.music = e.context.NewPlayer(source)
		e.music.SetVolume(e.musicVolume())
		e.setTrackPlaying(e.music)
	} else if e.musicLoading != e.musicName {
		e.startMusicDecode(e.musicName)
	}
	return nil
}
func (e *Engine) AmbientCuePlaying() bool {
	return e.ambientCue != nil && e.ambientCue.IsPlaying()
}

// PlayAmbientCue is the single finite sound-box voice on Environment Sound.
func (e *Engine) PlayAmbientCue(file string) error {
	if e.suspended || !e.readyNow() || e.volume*e.ambientMix == 0 || e.AmbientCuePlaying() {
		return nil
	}
	pcm, err := e.pcm(file)
	if err != nil {
		return err
	}
	e.ambientCue = e.context.NewPlayer(bytes.NewReader(pcm))
	e.ambientCue.SetVolume(e.volume * e.ambientMix * .178)
	e.ambientCue.Play()
	return nil
}

func (e *Engine) Update() error {
	if err := e.context.Err(); err != nil {
		return err
	}
	var first error
	kept := e.voices[:0]
	for _, v := range e.voices {
		if v.player.IsPlaying() {
			kept = append(kept, v)
		} else {
			if err := v.player.Err(); err != nil && first == nil {
				first = err
			}
		}
	}
	clear(e.voices[len(kept):])
	e.voices = kept
	return first
}
func (e *Engine) Close() error {
	var first error
	if e.ambientCue != nil {
		e.ambientCue.PauseAndStopReading()
		e.ambientCue = nil
	}
	for _, ch := range e.pending {
		<-ch
	}
	e.pending = nil
	if e.musicLoadingCh != nil {
		<-e.musicLoadingCh
		e.musicLoading, e.musicLoadingCh = "", nil
	}
	for _, v := range e.loops {
		v.player.PauseAndStopReading()
		if err := v.player.Err(); err != nil && first == nil {
			first = err
		}
	}
	e.loops = nil
	for _, v := range e.voices {
		v.player.PauseAndStopReading()
		if err := v.player.Err(); err != nil && first == nil {
			first = err
		}
	}
	if e.music != nil {
		e.music.PauseAndStopReading()
		if err := e.music.Err(); err != nil && first == nil {
			first = err
		}
	}
	e.voices = nil
	e.music = nil
	e.cache = nil
	return first
}

type loopReader struct {
	pcm    []byte
	offset int
	pan    atomic.Uint32
}

func (r *loopReader) setPan(pan float32) {
	r.pan.Store(math.Float32bits(min(1, max(-1, pan))))
}

func (r *loopReader) Read(dst []byte) (int, error) {
	if len(r.pcm) == 0 {
		return 0, io.EOF
	}
	frameAligned := r.offset%4 == 0 && len(dst)%4 == 0
	total := 0
	for total < len(dst) {
		n := copy(dst[total:], r.pcm[r.offset:])
		total += n
		r.offset = (r.offset + n) % len(r.pcm)
	}
	if pan := math.Float32frombits(r.pan.Load()); frameAligned && pan != 0 {
		channel, gain := 0, 1-pan
		if pan < 0 {
			channel, gain = 2, 1+pan
		}
		for i := channel; i < total; i += 4 {
			value := int16(binary.LittleEndian.Uint16(dst[i:]))
			binary.LittleEndian.PutUint16(dst[i:], uint16(int16(float32(value)*gain)))
		}
	}
	return total, nil
}
