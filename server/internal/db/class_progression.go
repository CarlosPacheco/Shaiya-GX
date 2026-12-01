package db

import (
	"context"
	"database/sql"
	"fmt"
)

// ClassKey identifies a playable race and job pair.
type ClassKey struct{ Race, Job uint8 }

const StartingSkillPoints = 5

func (k ClassKey) Playable() bool {
	masks := [...]uint8{0x23, 0x1c, 0x34, 0x0b}
	return k.Race < uint8(len(masks)) && k.Job < 6 && masks[k.Race]&(1<<k.Job) != 0
}

type Attributes struct {
	Str, Dex, Rec, Int, Wis, Luc uint16
}

type ClassProgression struct {
	Base, PerLevel                          Attributes
	StatPointsPerLevel, SkillPointsPerLevel uint16
}

func loadClassProgression(ctx context.Context, pool *sql.DB) (map[ClassKey]ClassProgression, error) {
	rows, err := pool.QueryContext(ctx, `SELECT Race, Job, BaseStr, BaseDex, BaseRec, BaseInt, BaseWis, BaseLuc,
		LevelStr, LevelDex, LevelRec, LevelInt, LevelWis, LevelLuc, StatPointsPerLevel, SkillPointsPerLevel
		FROM PS_GameDefs_ClassProgression`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	classes := make(map[ClassKey]ClassProgression)
	for rows.Next() {
		var k ClassKey
		var p ClassProgression
		b, l := &p.Base, &p.PerLevel
		if err := rows.Scan(&k.Race, &k.Job, &b.Str, &b.Dex, &b.Rec, &b.Int, &b.Wis, &b.Luc,
			&l.Str, &l.Dex, &l.Rec, &l.Int, &l.Wis, &l.Luc, &p.StatPointsPerLevel, &p.SkillPointsPerLevel); err != nil {
			return nil, err
		}
		if !k.Playable() {
			return nil, fmt.Errorf("invalid race %d and job %d", k.Race, k.Job)
		}
		classes[k] = p
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for race := uint8(0); race < 4; race++ {
		for job := uint8(0); job < 6; job++ {
			k := ClassKey{race, job}
			if _, ok := classes[k]; k.Playable() && !ok {
				return nil, fmt.Errorf("missing race %d and job %d", race, job)
			}
		}
	}
	return classes, nil
}
