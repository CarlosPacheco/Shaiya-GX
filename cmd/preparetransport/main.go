// preparetransport builds replacement catalogs from a legacy teleport rune INI.
package main

import (
	"flag"
	"fmt"
	"log"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/catalogfiles"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/npcquest"
	"github.com/Spelunkern/Shaiya-GX/internal/teleportrunes"
)

const runeEffect = 47

// Consumable families match the GX item editor. Types 30 and 95 supply
// lapis and lapisias.
var stackTypes = []uint8{25, 27, 28, 29, 30, 38, 41, 43, 44, 78, 79, 80, 94, 95, 99, 100, 101, 102, 103}

func prepareNPCs(doc *npcquest.Document, runes []teleportrunes.Rune) ([]byte, map[int16]int16, error) {
	cat := doc.Catalog
	const group int64 = 2
	npcs := cat[npcquest.NPCs]
	first := slices.IndexFunc(npcs, func(row npcquest.Row) bool { return row[0].(int64) > group })
	if first < 0 {
		first = len(npcs)
	}
	next := int64(0)
	for _, row := range npcs[:first] {
		if row[0] == group {
			next = row[1].(int64)
		}
	}
	ids := make(map[int16]int16, len(runes))
	var newNPCs, newGates []npcquest.Row
	for _, rune := range runes {
		name := fmt.Sprintf("Teleport Rune %d", rune.Index)
		if slices.ContainsFunc(npcs[:first], func(row npcquest.Row) bool { return row[0] == group && row[8] == name }) {
			return nil, nil, fmt.Errorf("gatekeeper %q already exists", name)
		}
		next++
		if next > math.MaxInt16 {
			return nil, nil, fmt.Errorf("gatekeeper %d is outside the ReqVg range", next)
		}
		ids[rune.Index] = int16(next)
		newNPCs = append(newNPCs, npcquest.Row{group, next, group, next, int64(0), int64(0), int64(0), int64(0), name, int64(0)})
		for slot, d := range [...]teleportrunes.Destination{rune.Light, rune.Fury, {}} {
			newGates = append(newGates, npcquest.Row{group, next, int64(slot + 1), int64(d.MapID),
				float64(float32(d.X)), float64(float32(d.Y)), float64(float32(d.Z)), int64(0)})
		}
	}
	// Gatekeepers are inserted before higher NPC groups. Encode uses native
	// string keys by row index, so move the original text keys with their rows.
	raw, err := npcquest.AppendGatekeepers(doc, newNPCs, newGates)
	return raw, ids, err
}

func patchItems(path string, ids map[int16]int16) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	items, err := sdata.ParseItems(raw)
	if err != nil {
		return nil, err
	}
	patches := make(map[sdata.ItemKey]sdata.ItemPatch)
	for key, item := range items {
		patch := sdata.ItemPatch{ReqVG: item.ReqVG, PreserveDescription: true}
		if item.Special == runeEffect {
			id, ok := ids[int16(item.ReqVG)]
			if !ok {
				return nil, fmt.Errorf("item %d/%d references unknown legacy rune %d", key.Type, key.TypeID, item.ReqVG)
			}
			patch.ReqVG = uint16(id)
		}
		if slices.Contains(stackTypes, key.Type) {
			patch.Stack = 255
		}
		if patch.Stack != 0 || patch.ReqVG != item.ReqVG {
			patches[key] = patch
		}
	}
	return sdata.PatchItemDefinitions(raw, patches)
}

func definitionSQL(ids map[int16]int16) string {
	var b strings.Builder
	var indices []string
	b.WriteString("BEGIN IMMEDIATE;\n")
	for _, index := range slices.Sorted(maps.Keys(ids)) {
		indices = append(indices, strconv.Itoa(int(index)))
	}
	b.WriteString("CREATE TEMP TABLE rune_migration_check (valid INTEGER CHECK (valid = 1));\n")
	fmt.Fprintf(&b, "INSERT INTO rune_migration_check SELECT NOT EXISTS (SELECT 1 FROM PS_GameDefs_Items WHERE Special=%d AND (ReqVg IS NULL OR ReqVg NOT IN (%s)));\n", runeEffect, strings.Join(indices, ","))
	fmt.Fprintf(&b, "UPDATE PS_GameDefs_Items SET ReqVg=CASE ReqVg")
	for _, index := range slices.Sorted(maps.Keys(ids)) {
		fmt.Fprintf(&b, " WHEN %d THEN %d", index, ids[index])
	}
	fmt.Fprintf(&b, " END WHERE Special=%d;\n", runeEffect)
	types := make([]string, 0, len(stackTypes))
	for _, typ := range stackTypes {
		types = append(types, strconv.Itoa(int(typ)))
	}
	fmt.Fprintf(&b, "UPDATE PS_GameDefs_Items SET Count=255 WHERE Type IN (%s) AND Count IS NOT 255;\n", strings.Join(types, ","))
	b.WriteString("DROP TABLE rune_migration_check;\nCOMMIT;\n")
	return b.String()
}

func run(npcPath, iniPath, itemPath, out string) error {
	doc, err := catalogfiles.Read(npcPath, catalogfiles.ParseNPCQuest)
	if err != nil {
		return err
	}
	runes, err := catalogfiles.Read(iniPath, catalogfiles.ParseTeleportRunes)
	if err != nil {
		return err
	}
	if len(runes) == 0 {
		return fmt.Errorf("legacy catalog has no teleport runes")
	}
	npcs, ids, err := prepareNPCs(doc, runes)
	if err != nil {
		return err
	}
	files := map[string][]byte{"NpcQuest.SData": npcs, "item-definitions.sql": []byte(definitionSQL(ids))}
	if itemPath != "" {
		items, err := patchItems(itemPath, ids)
		if err != nil {
			return err
		}
		files["Item.SData"] = items
	}
	if err := os.Mkdir(out, 0755); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if err := os.WriteFile(filepath.Join(out, name), files[name], 0644); err != nil {
			return err
		}
	}
	for _, index := range slices.Sorted(maps.Keys(ids)) {
		fmt.Printf("Legacy rune %d -> gatekeeper %d\n", index, ids[index])
	}
	return nil
}

func main() {
	npcPath := flag.String("npc", "", "Original NpcQuest.SData")
	iniPath := flag.String("runes", "", "Legacy TeleportRunes.ini")
	itemPath := flag.String("items", "", "Optional matching original Item.SData")
	out := flag.String("out", "", "New output directory for staged files")
	flag.Parse()
	if *npcPath == "" || *iniPath == "" || *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*npcPath, *iniPath, *itemPath, *out); err != nil {
		log.Fatal(err)
	}
}
