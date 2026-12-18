package npcquest

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func identifiers(t Table) []string {
	out := make([]string, len(t.Fields))
	for i, f := range t.Fields {
		out[i] = `"` + f.Name + `"`
	}
	return out
}

func Read(ctx context.Context, db queryer) (Catalog, error) {
	var c Catalog
	for i, t := range Tables {
		rows, err := readTable(ctx, db, t)
		if err != nil {
			return Catalog{}, err
		}
		c[i] = rows
	}
	return c, nil
}

func readTable(ctx context.Context, db queryer, t Table) ([]Row, error) {
	cols := identifiers(t)
	rows, err := db.QueryContext(ctx, "SELECT "+strings.Join(cols, ",")+" FROM "+t.Name+" ORDER BY "+strings.Join(cols[:t.Keys], ","))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Row
	for rows.Next() {
		row := make(Row, len(cols))
		dest := make([]any, len(cols))
		for i := range row {
			dest[i] = &row[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func Insert(ctx context.Context, tx *sql.Tx, c Catalog) error {
	for i, t := range Tables {
		if err := insertRows(ctx, tx, t, c[i]); err != nil {
			return err
		}
	}
	return nil
}

func insertRows(ctx context.Context, tx *sql.Tx, t Table, rows []Row) error {
	cols := identifiers(t)
	q := "INSERT INTO " + t.Name + " (" + strings.Join(cols, ",") + ") VALUES (?" + strings.Repeat(",?", len(cols)-1) + ")"
	stmt, err := tx.PrepareContext(ctx, q)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, row := range rows {
		if _, err := stmt.ExecContext(ctx, row...); err != nil {
			return fmt.Errorf("%s: %w", t.Name, err)
		}
	}
	return nil
}
