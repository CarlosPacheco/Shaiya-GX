#!/usr/bin/env python3
"""Define the four AP cards (items 100/251..254) in Item.SData and SQLite.

An AP card has the GX special 70 and ReqVg 1..4; sold to a merchant it
credits 10, 100, 1000 or 10000 Item Mall points per card. The Item Mall
products AP_1..AP_4 already deliver these items.

Idempotent: existing definitions are replaced only when they are free
placeholders or earlier AP cards. Backs up both files before writing.
Usage: tools/add_ap_cards.py --client-data DATA --database DB [--database DB...] --backup-dir DIR
"""
import argparse
from contextlib import closing
from pathlib import Path
import shutil
import sqlite3
import struct

from update_recreation_content import Native, clean_rune_body, string

SPECIAL_AP_CARD = 70
CARDS = [  # type id, ReqVg, icon cell in icon_somo2, points
    (251, 1, 241, 10), (252, 2, 242, 100), (253, 3, 243, 1000), (254, 4, 244, 10000),
]


def card_text(points):
    shown = f'{points:,}'
    return (f'AP Card ({shown})',
            f'Sell it to a merchant to add {shown} Item Mall points to your account.')


def placeholder(name, body):
    return body[35] in (0, SPECIAL_AP_CARD) and (body[35] == SPECIAL_AP_CARD or name.startswith(b'?') or not name.strip(b'\0'))


def patch_items(raw):
    src = Native(raw)
    count = src.word()
    if not 1 <= count <= 256:
        raise ValueError('Expected plaintext Item.SData')
    groups, template = [], None
    for _ in range(count):
        records = []
        for _ in range(src.word()):
            name, desc, body = src.string(), src.string(), bytearray(src.take(81))
            if (body[0], body[1]) == (100, 171):
                template = body[:]
            records.append((name, desc, body))
        groups.append(records)
    src.end()
    if template is None:
        raise ValueError('Missing the original recreation rune (100/171) used as template')
    family = groups[99]
    for type_id, req_vg, icon, points in CARDS:
        name, desc = card_text(points)
        body = clean_rune_body(template, req_vg)
        body[0], body[1], body[3], body[35], body[80] = 100, type_id, icon, SPECIAL_AP_CARD, 255
        struct.pack_into('<I', body, 67, 0)  # Buy
        struct.pack_into('<I', body, 71, 0)  # Sell: the operator may set a gold price
        record = (name.encode(), desc.encode(), body)
        for i, (old_name, _, old) in enumerate(family):
            if old[1] == type_id:
                if not placeholder(old_name, old):
                    raise ValueError(f'Item 100/{type_id} is already a real item')
                family[i] = record
                break
        else:
            family.append(record)
    family.sort(key=lambda r: r[2][1])
    out = bytearray(struct.pack('<I', len(groups)))
    for records in groups:
        out.extend(struct.pack('<I', len(records)))
        for name, desc, body in records:
            out.extend(string(name) + string(desc) + body)
    return bytes(out)


def apply_database(path):
    with closing(sqlite3.connect(path)) as db:
        db.row_factory = sqlite3.Row
        with db:
            template = db.execute('SELECT * FROM PS_GameDefs_Items WHERE ItemID=100171').fetchone()
            if template is None:
                raise ValueError('Missing SQL recreation rune (100171) used as template')
            empty = ('ReqStr', 'ReqDex', 'ReqRec', 'ReqInt', 'ReqWis', 'ReqLuc', 'ReqIg', 'Range', 'AttackTime',
                     'Effect1', 'Effect2', 'Effect3', 'Effect4', 'ConstHP', 'ConstSP', 'ConstMP', 'ConstStr',
                     'ConstDex', 'ConstRec', 'ConstInt', 'ConstWis', 'ConstLuc', 'Buy', 'Sell')
            for type_id, req_vg, _, points in CARDS:
                key = 100000 + type_id
                values = dict(template)
                values.update({k: 0 for k in empty if k in values})
                values.update(ItemID=key, Type=100, TypeID=type_id, ItemName=card_text(points)[0],
                              ReqVg=req_vg, Special=SPECIAL_AP_CARD, Count=255)
                existing = db.execute('SELECT ItemName, Special FROM PS_GameDefs_Items WHERE ItemID=?', (key,)).fetchone()
                if existing:
                    if existing['Special'] not in (0, SPECIAL_AP_CARD) or (existing['Special'] == 0 and not existing['ItemName'].startswith('?')):
                        raise ValueError(f'Item {key} is already a real item')
                    keys = [k for k in values if k not in ('RowID', 'ItemID')]
                    db.execute('UPDATE PS_GameDefs_Items SET ' + ','.join(f'"{k}"=?' for k in keys) + ' WHERE ItemID=?',
                               [values[k] for k in keys] + [key])
                else:
                    if 'RowID' in values:
                        values['RowID'] = db.execute('SELECT COALESCE(MAX(RowID),0)+1 FROM PS_GameDefs_Items').fetchone()[0]
                    columns = list(values)
                    db.execute('INSERT INTO PS_GameDefs_Items(' + ','.join(f'"{c}"' for c in columns) + ') VALUES(' +
                               ','.join('?' for _ in columns) + ')', [values[c] for c in columns])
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
    patched = patch_items(item.read_bytes())
    for database in args.database:
        apply_database(database)
    # A new file replaces the table (its old inode may be shared with archives).
    temporary = item.with_suffix('.SData.gx-new')
    temporary.write_bytes(patched)
    temporary.replace(item)
    print('AP cards 100/251..254 defined in', item, 'and', len(args.database), 'database(s)')


if __name__ == '__main__':
    main()
