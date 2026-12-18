// Package transfer holds the rules of the Transfer Cube, shared by GX World and
// the client: the lapis and the recreation (with its enchant) of one piece move
// to another of the same kind, as in Episode 6.
package transfer

import (
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/itemtype"
)

const (
	CubeEffect     = 105 // Items.Special
	CatalystEffect = 106 // Items.Special; ReqVg adds percentage points
	BaseChance     = 30
)

// Gear is what the rules read of a piece and its definition.
type Gear struct {
	Type     uint8
	Level    uint16 // required level
	Sockets  uint8  // lapis capacity
	RecStats uint8  // Items.Server: stats a recreation rolls
	RecMax   uint16 // Items.ReqWis: recreation cap
	Gems     [6]uint8
	Craft    string
}

// Refusal says why two pieces cannot transfer.
type Refusal int

const (
	Allowed Refusal = iota
	NotEquipment
	NothingToMove
	DifferentKind
	LowerLevel
	FewerSockets
	LessRecreation
)

// HasAbility reports lapis, recreation or enchant on the piece.
func (g Gear) HasAbility() bool {
	return g.Gems != [6]uint8{} || strings.Trim(g.Craft, "0 ") != ""
}

func equipment(t uint8) bool {
	rt := itemtype.Real(t)
	return rt >= 1 && rt <= 25
}

// Check tells whether source may move its ability to target.
func Check(source, target Gear) Refusal {
	switch {
	case !equipment(source.Type) || !equipment(target.Type):
		return NotEquipment
	case !source.HasAbility():
		return NothingToMove
	case itemtype.Real(source.Type) != itemtype.Real(target.Type):
		return DifferentKind
	case target.Level < source.Level:
		return LowerLevel
	case target.Sockets < source.Sockets:
		return FewerSockets
	case target.RecStats < source.RecStats || target.RecMax < source.RecMax:
		return LessRecreation
	}
	return Allowed
}

// Chance is the success percentage with a catalyst's bonus.
func Chance(bonus int) int { return min(BaseChance+max(bonus, 0), 100) }
