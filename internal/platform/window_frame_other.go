//go:build !(linux || freebsd || netbsd || openbsd) || (x11 && !wayland)

package platform

type frameCallback struct{}

func (*Window) frameReady() bool           { return true }
func (*Window) RequestFrameCallback() bool { return false }
func (*Window) CancelFrameCallback()       {}
func (*frameCallback) close()              {}
