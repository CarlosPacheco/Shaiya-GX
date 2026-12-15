package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// mallHistoryRows formats the account's point log, one line per operation. The
// rules are the original NCash log's: a purchase and a gift spend points, an AP
// card adds them, and every row keeps the balance left afterwards. The icon is
// the product's, as in the list it was bought from.
func (a *App) mallHistoryRows() []ui.MallHistoryRow {
	rows := make([]ui.MallHistoryRow, 0, len(a.state.Mall.History))
	for _, e := range a.state.Mall.History {
		product, known := a.mallProduct(e.Code)
		row := ui.MallHistoryRow{
			Icon: product.Icon, UV: product.UV, Badge: product.Badge,
			Name:    product.Name,
			Date:    time.Unix(int64(e.Date), 0).Format("2006-01-02 15:04"),
			Amount:  a.msg.Format(12429, map[string]string{"v": fmt.Sprint(e.Cost)}),
			Balance: a.msg.Format(12431, map[string]string{"v": fmt.Sprint(e.Remaining)}),
		}
		if !known {
			row.Name = e.Code
		}
		switch e.UseType {
		case proto.MallLogGift:
			row.Gift = true
			row.Name = a.msg.Format(12426, map[string]string{"v": row.Name, "v2": e.Target})
		case proto.MallLogAPCard:
			row.Name, row.Credit = a.tr(12427), true
			row.Amount = a.msg.Format(12430, map[string]string{"v": fmt.Sprint(e.Cost)})
		}
		rows = append(rows, row)
	}
	return rows
}

// mallProduct finds a catalog product by its code.
func (a *App) mallProduct(code string) (ui.MallProduct, bool) {
	for _, category := range a.mall.products {
		for _, p := range category {
			if strings.EqualFold(p.Code, code) {
				return p, true
			}
		}
	}
	return ui.MallProduct{}, false
}
