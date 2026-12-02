package render

// QuadDrawer is the 2D subset used by UI widgets and font rendering.
type QuadDrawer interface {
	Draw(texture *Texture, x, y, w, h, u0, v0, u1, v1 float32, tint [4]float32)
	DrawImage(texture *Texture, x, y float32)
	Flush()
}

// ClippedQuadDrawer supports nested clipping for scrollable widgets.
type ClippedQuadDrawer interface {
	QuadDrawer
	ClipRect(x, y, w, h float32) func()
}
