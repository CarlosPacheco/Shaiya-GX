#!/usr/bin/env python3
"""Make fixed-amount potions restore the percentage their description states.

The native healing, stamina, mana and super potions describe a percentage
("restores HP by 50 percent") but carry fixed amounts. Like the Etain
Potion, they become special 17 (percentage of the maximum) with that
percentage in ConstHP/SP/MP, in Item.SData and SQLite. Only potions whose
description states one percentage change; the restored pools stay the same.
Idempotent; backs up both files first.
Usage: tools/percent_potions.py --client-data DATA --database DB [--database DB...] --backup-dir DIR
"""
import argparse
from contextlib import closing
from pathlib import Path
import re
import shutil
import sqlite3
import struct

from update_recreation_content import Native, string

SPECIAL_PERCENT = 17
POOLS = ((47, 'ConstHP'), (49, 'ConstSP'), (51, 'ConstMP'))
PERCENT = re.compile(rb'\bby (\d{1,3}) percent\b')


def percent_potions(raw):
    """Returns the patched table and {item id: (percent, pools)}."""
    src = Native(raw)
    count = src.word()
    if not 1 <= count <= 256:
        raise ValueError('Expected plaintext Item.SData')
    out = bytearray(struct.pack('<I', count))
    changed = {}
    for _ in range(count):
        n = src.word()
        out.extend(struct.pack('<I', n))
        for _ in range(n):
            name, desc, body = src.string(), src.string(), bytearray(src.take(81))
            pools = [field for offset, field in POOLS if struct.unpack_from('<H', body, offset)[0]]
            found = PERCENT.findall(desc)
            if body[35] == 0 and body[0] == 25 and pools and len(set(found)) == 1 and 1 <= int(found[0]) <= 100:
                percent = int(found[0])
                body[35] = SPECIAL_PERCENT
                for offset, field in POOLS:
                    if field in pools:
                        struct.pack_into('<H', body, offset, percent)
                changed[body[0] * 1000 + body[1]] = (percent, pools)
            out.extend(string(name) + string(desc) + body)
    src.end()
    return bytes(out), changed


def apply_database(path, changed):
    with closing(sqlite3.connect(path)) as db:
        with db:
            for key, (percent, pools) in changed.items():
                row = db.execute('SELECT Special FROM PS_GameDefs_Items WHERE ItemID=?', (key,)).fetchone()
                if row is None or row[0] not in (0, SPECIAL_PERCENT):
                    raise ValueError(f'Item {key} differs from the client table')
                db.execute('UPDATE PS_GameDefs_Items SET Special=?,' + ','.join(f'{p}=?' for p in pools) + ' WHERE ItemID=?',
                           [SPECIAL_PERCENT] + [percent] * len(pools) + [key])
            if db.execute('PRAGMA integrity_check').fetchone()[0] != 'ok':
                raise ValueError('Database integrity failure')


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--client-data', type=Path, required=True)
    ap.add_argument('--database', type=Path, action='append', required=True)
    ap.add_argument('--backup-dir', type=Path, required=True)
    args = ap.parse_args()
    item = args.client_data / 'Item/Item.SData'
    args.backup_dir.mkdir(parents=True, exist_ok=True)
    shutil.copy2(item, args.backup_dir / 'Item.SData')
    for i, database in enumerate(args.database):
        shutil.copy2(database, args.backup_dir / f'{i}-{database.name}')
    patched, changed = percent_potions(item.read_bytes())
    for database in args.database:
        apply_database(database, changed)
    temporary = item.with_suffix('.SData.gx-new')
    temporary.write_bytes(patched)
    temporary.replace(item)
    for key, (percent, pools) in sorted(changed.items()):
        print(key, f'{percent}%', '/'.join(p[5:] for p in pools))
    print(len(changed), 'potions now restore a percentage')


if __name__ == '__main__':
    main()
