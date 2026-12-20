package app

import (
	"fmt"
	"strings"
)

// setLinkedLapis adds the item tooltip's list of linked lapis (the trade
// partner's item), so that what is offered is plain to see.
func (a *App) setLinkedLapis(ids [6]uint8) {
	e := &a.tooltipContent.tooltipExtra
	e.linked, e.linkedNames = nil, nil
	for _, id := range ids {
		d := a.itemsItem(30, id)
		if id == 0 || d == nil {
			continue
		}
		name := d.Name
		if name == "" {
			name = strings.ReplaceAll(a.tr(12303), "<v>", fmt.Sprint(id))
		}
		e.linked, e.linkedNames = append(e.linked, d), append(e.linkedNames, name)
	}
}
