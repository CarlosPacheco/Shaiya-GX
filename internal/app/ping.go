package app

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

// A draggable latency meter against the host. It
// starts under the minimap clock and remembers where it was left.
const (
	pingWidth, pingHeight = 84, 17
)

type pingHUD struct {
	next         time.Time
	x, y         int
	placed, drag bool
	grabX, grabY int
	wasDown      bool
}

func pingFile() (string, error) {
	ini, err := configINIPath()
	return filepath.Join(filepath.Dir(ini), "ping.pos"), err
}

func (a *App) pingPosition(w, h int) (int, int) {
	p := &a.ping
	if !p.placed {
		if path, err := pingFile(); err == nil {
			if raw, err := os.ReadFile(path); err == nil {
				if n, _ := fmt.Sscan(string(raw), &p.x, &p.y); n == 2 {
					p.placed = true
				}
			}
		}
	}
	x, y := p.x, p.y
	if !p.placed {
		mx, my := a.minimap.Origin(w, h)
		x, y = mx+30, my+200
	}
	return max(0, min(x, w-pingWidth)), max(0, min(y, h-pingHeight))
}

// updatePing probes once a second and takes the pointer while dragged, so a
// drag never walks the character.
func (a *App) updatePing(in *platform.Input, w, h int) {
	p := &a.ping
	pressed := in.MouseDown && !p.wasDown
	p.wasDown = in.MouseDown
	if a.screen != screenWorld || a.world == nil {
		p.drag = false
		return
	}
	if now := time.Now(); now.After(p.next) {
		p.next = now.Add(time.Second)
		a.world.Ping()
	}
	x, y := a.pingPosition(w, h)
	if pressed && in.MouseX >= x && in.MouseX < x+pingWidth && in.MouseY >= y && in.MouseY < y+pingHeight {
		p.drag, p.grabX, p.grabY = true, in.MouseX-x, in.MouseY-y
		p.x, p.y, p.placed = x, y, true
	}
	if !p.drag {
		return
	}
	p.x, p.y = in.MouseX-p.grabX, in.MouseY-p.grabY
	if !in.MouseDown {
		p.drag = false
		p.x, p.y = a.pingPosition(w, h)
		if path, err := pingFile(); err == nil {
			_ = os.WriteFile(path, []byte(fmt.Sprintf("%d %d\n", p.x, p.y)), 0o600)
		}
	}
	in.MouseDown, in.Clicked, in.Pressed = false, false, false
}

func (a *App) drawPing(w, h int) {
	if a.font == nil || a.screen != screenWorld || a.world == nil || a.worldUIHidden() {
		return
	}
	text, color := "Ping: --", performanceNeutral
	if rtt, ok := a.world.RTT(); ok {
		ms := rtt.Milliseconds()
		text = fmt.Sprintf("Ping: %d ms", ms)
		switch {
		case ms <= 80:
			color = performanceGood
		case ms <= 150:
			color = performanceFair
		case ms <= 250:
			color = performanceWarn
		default:
			color = performanceBad
		}
	}
	x, y := a.pingPosition(w, h)
	a.font.DrawOutlined(a.sprites, text, x, y, color)
}
