package db

import (
	"fmt"
)

// MallLogEntry is one PS_GameData_PointLog row of an account.
type MallLogEntry struct {
	UseType         uint8
	Date            uint32
	Code, Target    string
	Cost, Remaining uint32
}

// MallHistory returns the newest Item Mall point log rows of an account,
// purchases, gifts and AP card credits, as the original NCash procedures wrote
// them.
func MallHistory(userUID uint32, limit int) ([]MallLogEntry, error) {
	pool, err := ReadPool()
	if err != nil {
		return nil, err
	}
	c, cancel := ctx()
	defer cancel()
	rows, err := pool.QueryContext(c, `SELECT UseType, COALESCE(CAST(strftime('%s', UseDate) AS INTEGER), 0), COALESCE(ProductCode, ''), COALESCE(TargetName, ''), UsePoint, RemainPoint FROM PS_GameData_PointLog WHERE UserUID = ?1 AND UseType IN (1, 2, 3) ORDER BY UseDate DESC, rowid DESC LIMIT ?2`, int32(userUID), limit)
	if err != nil {
		return nil, fmt.Errorf("mall history: %w", err)
	}
	defer rows.Close()
	var out []MallLogEntry
	for rows.Next() {
		var e MallLogEntry
		var kind, date, cost, remaining int64
		if err := rows.Scan(&kind, &date, &e.Code, &e.Target, &cost, &remaining); err != nil {
			return nil, err
		}
		e.UseType, e.Date = uint8(kind), uint32(max(date, 0))
		e.Cost, e.Remaining = uint32(max(cost, 0)), uint32(max(remaining, 0))
		out = append(out, e)
	}
	return out, rows.Err()
}
