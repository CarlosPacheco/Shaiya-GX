package audio

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"strings"
	"sync"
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
	clock                            uint64
	voices                           []voice
	loops                            map[string]*ambientVoice
	pending                          map[string]chan decodedAudio
	music                            *oto.Player
	musicName                        string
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
		e.music.SetVolume(e.volume * e.musicMix * 0.4)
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

func (e *Engine) rememberPCM(key string, pcm []byte) {
	const limit = 32 << 20
	if old, ok := e.cache[key]; ok {
		e.cacheBytes -= len(old.pcm)
		delete(e.cache, key)
	}
	if len(pcm) > limit {
		return
	}
	for e.cacheBytes+len(pcm) > limit {
		oldest := ""
		stamp := ^uint64(0)
		for k, v := range e.cache {
			if v.used < stamp {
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
	if !e.readyNow() || e.musicName == file {
		return nil
	}
	e.musicName = file
	if e.music != nil {
		p := e.music
		p.PauseAndStopReading()
		e.music = nil
		if err := p.Err(); err != nil {
			return err
		}
	}
	if file == "" || e.volume == 0 {
		return nil
	}
	e.takePrewarmed(strings.ToLower(file))
	pcm, err := e.pcm(file)
	if err != nil {
		return err
	}
	e.music = e.context.NewPlayer(&loopReader{pcm: pcm})
	e.music.SetVolume(e.volume * e.musicMix * 0.4)
	e.setTrackPlaying(e.music)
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
	for _, ch := range e.pending {
		<-ch
	}
	e.pending = nil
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
}

func (r *loopReader) Read(dst []byte) (int, error) {
	if len(r.pcm) == 0 {
		return 0, io.EOF
	}
	total := 0
	for total < len(dst) {
		n := copy(dst[total:], r.pcm[r.offset:])
		total += n
		r.offset = (r.offset + n) % len(r.pcm)
	}
	return total, nil
}
