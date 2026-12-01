package app

import (
	"fmt"
	"math"
	"regexp"
	"runtime"
	"strings"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// System icons are 11x11 pixel-art cells packed in one atlas row.
const systemIconSize = 11

const (
	iconNone = iota - 1
	iconWindows
	iconLinux
	iconApple
	iconAMD
	iconNVIDIA
	iconIntel
	systemIconCount
)

var systemIconPalette = map[byte][4]byte{
	'B': {0, 164, 239, 255},   // Windows
	'k': {34, 34, 34, 255},    // Tux body
	'w': {245, 245, 245, 255}, // Tux belly
	'y': {250, 190, 20, 255},  // Tux beak and feet
	'g': {216, 216, 220, 255}, // Apple
	'r': {237, 28, 36, 255},   // AMD
	'n': {118, 185, 0, 255},   // NVIDIA
	'b': {0, 113, 197, 255},   // Intel
}

var systemIconArt = [systemIconCount][]string{
	iconWindows: {
		"BBBBB.BBBBB", "BBBBB.BBBBB", "BBBBB.BBBBB", "BBBBB.BBBBB", "BBBBB.BBBBB",
		"...........",
		"BBBBB.BBBBB", "BBBBB.BBBBB", "BBBBB.BBBBB", "BBBBB.BBBBB", "BBBBB.BBBBB",
	},
	iconLinux: {
		"...kkkkk...", "..kkkkkkk..", "..kwkkkwk..", "..kkyyykk..", ".kkwwywwkk.", ".kwwwwwwwk.",
		"kkwwwwwwwkk", "kkwwwwwwwkk", ".kwwwwwwwk.", ".yykkkkkyy.", "yyyy...yyyy",
	},
	iconApple: {
		"......gg...", ".....gg....", "..ggg.ggg..", ".ggggggggg.", "ggggggggg..", "gggggggg...",
		"gggggggg...", "ggggggggg..", ".ggggggggg.", "..ggggggg..", "...gg.gg...",
	},
	iconAMD: {
		"...........", ".rrrrrrrrrr", "..rrrrrrrrr", ".........rr", "...r.....rr", "..rr.....rr",
		".rrr.....rr", ".rrrr....rr", ".rrrrr...rr", ".rrrrrr..rr", "...........",
	},
	iconNVIDIA: {
		"...........", ".nnnnnnnnn.", "nnnnnnnnnnn", "nnn.....nnn", "nn..nnn..nn", "n..nn.nn..n",
		"nn..nnn..nn", "nnn.....nnn", "nnnnnnnnnnn", ".nnnnnnnnn.", "...........",
	},
	iconIntel: {
		"...........", ".bbbbbbbbb.", "bbbbwbbbbbb", "bbbbbbbbbbb", "bbbbwbbbbbb", "bbbbwbbbbbb",
		"bbbbwbbbbbb", "bbbbwwbbbbb", ".bbbbbbbbb.", "...........", "...........",
	},
}

type systemInfoItem struct {
	icon int
	text string
}

func systemIconAtlas() *img.RGBA {
	w := systemIconSize * systemIconCount
	atlas := &img.RGBA{W: w, H: systemIconSize, Pix: make([]byte, w*systemIconSize*4)}
	for icon, rows := range systemIconArt {
		for y, row := range rows {
			for x := 0; x < len(row) && x < systemIconSize; x++ {
				if c, ok := systemIconPalette[row[x]]; ok {
					copy(atlas.Pix[(y*w+icon*systemIconSize+x)*4:], c[:])
				}
			}
		}
	}
	return atlas
}

func osIcon(goos string) int {
	switch goos {
	case "windows":
		return iconWindows
	case "darwin":
		return iconApple
	case "linux", "freebsd", "openbsd", "netbsd":
		return iconLinux
	}
	return iconNone
}

func vendorIcon(names ...string) int {
	text := strings.ToLower(strings.Join(names, " "))
	switch {
	case strings.Contains(text, "nvidia") || strings.Contains(text, "geforce"):
		return iconNVIDIA
	case strings.Contains(text, "amd") || strings.Contains(text, "radeon") || strings.Contains(text, "ati "):
		return iconAMD
	case strings.Contains(text, "intel"):
		return iconIntel
	case strings.Contains(text, "apple"):
		return iconApple
	}
	return iconNone
}

var (
	cpuNoise       = regexp.MustCompile(`\((R|TM|tm|r)\)|®|™|\s+CPU\s*@.*$|\s+@\s.*$|\s+\d+-Core Processor$|\s+Processor$|\s+with Radeon.*$`)
	gpuParenthesis = regexp.MustCompile(`\s*\(.*$`)
	spaces         = regexp.MustCompile(`\s+`)
)

func cleanCPUName(name string) string {
	name = spaces.ReplaceAllString(cpuNoise.ReplaceAllString(name, ""), " ")
	return strings.TrimSpace(name)
}

// cleanGPUName drops Mesa driver details and NVIDIA's "/PCIe/SSE2" suffix.
func cleanGPUName(renderer string) string {
	renderer, _, _ = strings.Cut(renderer, "/")
	renderer = gpuParenthesis.ReplaceAllString(renderer, "")
	return strings.TrimSpace(spaces.ReplaceAllString(renderer, " "))
}

func detectSystemInfo(ramTotal uint64) []systemInfoItem {
	cpu := cleanCPUName(platform.CPUModel())
	renderer, vendor := render.GPUName()
	gpu := cleanGPUName(renderer)
	items := []systemInfoItem{{osIcon(runtime.GOOS), platform.OSName()}}
	if cpu != "" && cpu != "unknown" {
		items = append(items, systemInfoItem{vendorIcon(cpu), cpu})
	}
	if gpu != "" {
		items = append(items, systemInfoItem{vendorIcon(renderer, vendor), gpu})
	}
	if ramTotal > 0 {
		items = append(items, systemInfoItem{iconNone, fmt.Sprintf("RAM %.0f GiB", math.Ceil(float64(ramTotal)/(1<<30)))})
	}
	return items
}

// drawSystemInfo draws OS, CPU, GPU and RAM centered under the metrics line.
func (a *App) drawSystemInfo(w, y int) {
	p := &a.performance
	if p.system == nil {
		ram := p.ramTotal
		if ram == 0 {
			ram, _ = platform.TotalMemoryBytes()
		}
		p.system = detectSystemInfo(ram)
		p.systemIcons = render.Upload(img.Texture{RGBA: systemIconAtlas()})
	}
	const gap = 3
	separator := " | "
	width := 0
	for i, item := range p.system {
		if i > 0 {
			width += a.font.Width(separator)
		}
		if item.icon != iconNone {
			width += systemIconSize + gap
		}
		width += a.font.Width(item.text)
	}
	x := max(2, (w-width)/2)
	for i, item := range p.system {
		if i > 0 {
			a.font.DrawOutlined(a.sprites, separator, x, y, performanceNeutral)
			x += a.font.Width(separator)
		}
		if item.icon != iconNone {
			a.drawSystemIcon(item.icon, x, y+1)
			x += systemIconSize + gap
		}
		a.font.DrawOutlined(a.sprites, item.text, x, y, performanceNeutral)
		x += a.font.Width(item.text)
	}
}

func (a *App) drawSystemIcon(icon, x, y int) {
	t := a.performance.systemIcons
	u0 := float32(icon) / systemIconCount
	u1 := float32(icon+1) / systemIconCount
	s := float32(systemIconSize)
	for _, o := range [][2]float32{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		a.sprites.Draw(t, float32(x)+o[0], float32(y)+o[1], s, s, u0, 0, u1, 1, [4]float32{0, 0, 0, .85})
	}
	a.sprites.Draw(t, float32(x), float32(y), s, s, u0, 0, u1, 1, [4]float32{1, 1, 1, .95})
}
