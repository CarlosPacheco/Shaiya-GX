// Package chaos reads ChaoticSquare.ini, the synthesis recipes of each
// Chaotic Square item (Shaiya Core's format).
package chaos

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	FileName = "ChaoticSquare.ini"

	SquareEffect = 99  // Items.Special of a Chaotic Square
	HammerEffect = 102 // Items.Special of a crafting hammer; ReqVg is its bonus

	Cells   = 24 // material cells around the product
	Results = 40 // recipes one square may list

	// Success rates are in ten thousandths.
	FullRate = 10000
	MinRate  = 100
	// Each GoldPerPercent of Fortune Money adds one percent.
	GoldPerPercent = 100_000_000
	MinMoney       = GoldPerPercent / 100
	MaxMoney       = GoldPerPercent * 5
)

type Item struct{ Type, TypeID, Count uint8 }

type Recipe struct {
	Rate      int
	Materials [Cells]Item
	Product   Item
}

// Book holds each square's recipes by its item id (type*1000+typeid).
type Book map[int][]Recipe

// MoneyBonus is the rate Fortune Money adds and the gold it costs.
func MoneyBonus(money uint32) (rate int, cost uint32) {
	money = min(money, MaxMoney)
	if money < MinMoney {
		return 0, 0
	}
	return int(uint64(money) * MinRate / GoldPerPercent), money
}

// Need totals the recipe's materials per item.
func (r Recipe) Need() map[[2]uint8]int {
	need := map[[2]uint8]int{}
	for _, m := range r.Materials {
		if m.Type != 0 && m.TypeID != 0 && m.Count != 0 {
			need[[2]uint8{m.Type, m.TypeID}] += int(m.Count)
		}
	}
	return need
}

// Read parses every section. A malformed one is an error.
func Read(r io.Reader) (Book, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	book := Book{}
	var section string
	keys := map[string]string{}
	flush := func() error {
		if section == "" {
			return nil
		}
		list := func(key string) (v [Cells]uint8, err error) {
			parts := strings.Split(keys[key], ",")
			if len(parts) > Cells {
				return v, fmt.Errorf("%s has more than %d entries", key, Cells)
			}
			for i, p := range parts {
				n, err := strconv.ParseUint(strings.TrimSpace(p), 10, 8)
				if err != nil {
					return v, fmt.Errorf("%s: %q", key, p)
				}
				v[i] = uint8(n)
			}
			return v, nil
		}
		var errs []error
		number := func(key string, lo, hi int) int {
			n, err := strconv.Atoi(keys[key])
			if err != nil || n < lo || n > hi {
				errs = append(errs, fmt.Errorf("%s=%q", key, keys[key]))
			}
			return n
		}
		id := number("itemid", 1001, 255255)
		recipe := Recipe{Rate: number("successrate", 1, 100) * MinRate, Product: Item{
			uint8(number("createtype", 1, 255)), uint8(number("createtypeid", 1, 255)), uint8(number("createcount", 1, 255))}}
		types, e1 := list("materialtype")
		ids, e2 := list("materialtypeid")
		counts, e3 := list("materialcount")
		if err := errors.Join(append(errs, e1, e2, e3)...); err != nil {
			return fmt.Errorf("[%s]: %w", section, err)
		}
		for i := range recipe.Materials {
			recipe.Materials[i] = Item{types[i], ids[i], counts[i]}
		}
		if len(recipe.Need()) == 0 {
			return fmt.Errorf("[%s] has no materials", section)
		}
		if len(book[id]) == Results {
			return fmt.Errorf("[%s]: square %d already has %d recipes", section, id, Results)
		}
		book[id] = append(book[id], recipe)
		return nil
	}
	sc := bufio.NewScanner(bytes.NewReader(bytes.TrimPrefix(raw, []byte("\ufeff"))))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			if err := flush(); err != nil {
				return nil, err
			}
			section, keys = line[1:len(line)-1], map[string]string{}
		} else if k, v, ok := strings.Cut(line, "="); ok && !strings.HasPrefix(line, ";") {
			keys[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
		}
	}
	if err := errors.Join(sc.Err(), flush()); err != nil {
		return nil, err
	}
	return book, nil
}
