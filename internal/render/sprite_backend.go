package render

// SpriteBackend implements the client sprite batch on a graphics device.
// Scene depth is kept separate because it is supplied by the 3D pass.
type SpriteBackend interface {
	ClippedQuadDrawer
	Begin(w, h int)
	Close()
	DrawFlat(t *Texture, x, y, w, h float32, tint [4]float32)
	DrawAdditive(t *Texture, x, y, w, h, u0, v0, u1, v1 float32, tint [4]float32, useAlpha bool)
	DrawGrayscale(t *Texture, x, y, w, h, u0, v0, u1, v1 float32, tint [4]float32)
	DrawCircle(t *Texture, x, y, diameter, u0, v0, u1, v1 float32, tint [4]float32)
	DrawRotated(t *Texture, cx, cy, w, h, angle, u0, v0, u1, v1 float32, tint [4]float32)
	DrawCooldown(t *Texture, x, y, size, remaining float32, tint [4]float32)
	DrawMasked(t, mask *Texture, x, y float32)
	DrawPortrait(t *Texture, x, y, w, h float32)
}

// SpriteDepth connects a backend sprite batch with the active scene depth.
type SpriteDepth interface {
	CaptureNameDepth(w, h int)
	InvalidateNameDepth()
	NameDepth(depth float32)
	NameVisibleAt(x, y, w, h int, depth float32) bool
	NameHoverVisibleAt(x, y, w, h int, depth float32) bool
	NameAttackHoverVisibleAt(x, y, w, h int, depth float32) bool
	ResetHoverDepth()
}

func NewDeviceSprites(backend SpriteBackend, depth SpriteDepth) *Sprites {
	return &Sprites{backend: backend, backendDepth: depth}
}
