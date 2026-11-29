package scene

import "github.com/Spelunkern/Shaiya-GX/internal/render"

const (
	cloakContactScale     = float32(8)
	cloakContactRows      = 16
	cloakContactColumns   = 11
	cloakContactMiddle    = (cloakContactColumns - 1) * .5
	cloakContactClearance = float32(.055)
)

// A depth field in the animated back's coordinates. Projecting onto this
// field lets one side of the cape clear the torso independently of the other.
type cloakContactContour [cloakContactRows][cloakContactColumns]float32

func (c *cloakContactContour) add(side, height, rear render.V3, axes [3]render.V3, x, y, z float32) {
	var halfX, halfY, halfZ, left, right, below, above float32
	for _, axis := range axes {
		ex, ey, ez := axis.Dot(side), axis.Dot(height), axis.Dot(rear)
		halfX += absCloakContact(ex)
		halfY += absCloakContact(ey)
		halfZ += absCloakContact(ez)
		left += absCloakContact(ez - ex)
		right += absCloakContact(ez + ex)
		below += absCloakContact(ez - ey)
		above += absCloakContact(ez + ey)
	}
	// One sample influences the cells on both sides of it. Include their
	// full width in the projected interval so interpolation stays outside.
	const cell = 1 / cloakContactScale
	const outer = cell + .025
	firstX := max(0, int((x-halfX-outer)*cloakContactScale+cloakContactMiddle)+1)
	lastX := min(cloakContactColumns-1, int((x+halfX+outer)*cloakContactScale+cloakContactMiddle))
	firstY := max(0, int((y-halfY-outer)*cloakContactScale)+1)
	lastY := min(cloakContactRows-1, int((y+halfY+outer)*cloakContactScale))
	for i := firstY; i <= lastY; i++ {
		yy := float32(i)*cell - y
		vertical := min(halfZ, below+yy+outer, above-yy+outer)
		for j := firstX; j <= lastX; j++ {
			xx := (float32(j)-cloakContactMiddle)*cell - x
			protrusion := min(vertical, left+xx+outer, right-xx+outer)
			c[i][j] = max(c[i][j], z+protrusion+.025)
		}
	}
}

func (c *cloakContactContour) at(x, y float32) float32 {
	u := max(0, min(cloakContactColumns-1, x*cloakContactScale+cloakContactMiddle))
	v := max(0, min(cloakContactRows-1, y*cloakContactScale))
	j, i := min(int(u), cloakContactColumns-2), min(int(v), cloakContactRows-2)
	a, b := u-float32(j), v-float32(i)
	near, far := &c[i], &c[i+1]
	lower := near[j] + a*(near[j+1]-near[j])
	upper := far[j] + a*(far[j+1]-far[j])
	return lower + b*(upper-lower)
}

func (c *cloakContactContour) coverFlanks() {
	// A point on either side must also clear the body between it and
	// the spine. Keep the center local so an extended arm only displaces
	// the cloth on its own side.
	mid := int(cloakContactMiddle)
	for y := range c {
		row := &c[y]
		for x := mid - 1; x >= 0; x-- {
			row[x] = max(row[x], row[x+1])
		}
		for x := mid + 1; x < len(row); x++ {
			row[x] = max(row[x], row[x-1])
		}
	}
}

func absCloakContact(v float32) float32 { return max(v, -v) }
