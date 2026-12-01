#!/usr/bin/env python3
"""Prepare the existing GM lapisias in a matching Item.SData and SQLite database."""

import argparse
from contextlib import closing
from pathlib import Path
import shutil
import sqlite3
import struct
import tempfile

from update_recreation_content import Native, string

SPECIAL = 71
LAPISIAS = (
    (1, 3, "GM Weapon Lapisia", "Enhances a weapon by one level with a 100% success rate."),
    (6, 8, "GM Armor Lapisia", "Enhances armor by one level with a 100% success rate."),
)


def check_target(name, special, expected_name):
    if (special == 0 and name.startswith("GM?")) or (special == SPECIAL and name == expected_name):
        return
    raise ValueError(f"Unexpected GM lapisia definition: {name!r}, Special {special}")


def patch_items(raw):
    src = Native(raw)
    count = src.word()
    if not 95 <= count <= 256:
        raise ValueError("Expected plaintext Item.SData with a lapisia family")
    groups = []
    for _ in range(count):
        groups.append([(src.string(), src.string(), src.take(81)) for _ in range(src.word())])
    src.end()
    family = groups[94]
    positions = {body[1]: i for i, (_, _, body) in enumerate(family) if body[0] == 95}
    for source, target, name, description in LAPISIAS:
        _, _, original = family[positions[source]]
        old_name, _, old = family[positions[target]]
        check_target(old_name.rstrip(b"\0").decode("latin-1"), old[35], name)
        body = bytearray(original)
        body[1], body[3], body[35] = target, old[3], SPECIAL
        body[75:77] = old[75:77]  # Preserve catalog grade references.
        family[positions[target]] = (name.encode() + b"\0", description.encode() + b"\0", body)
    out = bytearray(struct.pack("<I", count))
    for group in groups:
        out.extend(struct.pack("<I", len(group)))
        for name, description, body in group:
            out.extend(string(name) + string(description) + body)
    return bytes(out)


def apply_database(db):
    db.row_factory = sqlite3.Row
    fields = {row["name"] for row in db.execute("PRAGMA table_info(PS_GameDefs_Items)")}
    with db:
        for source, target, name, _ in LAPISIAS:
            original = db.execute("SELECT * FROM PS_GameDefs_Items WHERE ItemID=?", (95000 + source,)).fetchone()
            old = db.execute("SELECT * FROM PS_GameDefs_Items WHERE ItemID=?", (95000 + target,)).fetchone()
            if original is None or old is None or (original["Type"], old["Type"]) != (95, 95):
                raise ValueError(f"Missing lapisia definitions for 95/{source} and 95/{target}")
            check_target(old["ItemName"], old["Special"], name)
            values = {k: original[k] for k in original.keys() if k in fields and k not in {
                "RowID", "ItemID", "Type", "TypeID", "Grade", "Icon",
            }}
            values.update(ItemName=name, Special=SPECIAL)
            assignments = ", ".join(f'"{key}"=?' for key in values)
            db.execute(f"UPDATE PS_GameDefs_Items SET {assignments} WHERE ItemID=?",
                       (*values.values(), 95000 + target))
        if db.execute("PRAGMA integrity_check").fetchone()[0] != "ok":
            raise ValueError("Database integrity check failed")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--client-data", type=Path, required=True)
    parser.add_argument("--database", type=Path, required=True)
    parser.add_argument("--backup-dir", type=Path, required=True)
    args = parser.parse_args()
    item_table = args.client_data / "Item/Item.SData"
    content = patch_items(item_table.read_bytes())
    args.backup_dir.mkdir(parents=True)
    shutil.copy2(item_table, args.backup_dir / "Item.SData")
    db_uri = args.database.resolve().as_uri() + "?mode=rw"
    with closing(sqlite3.connect(db_uri, uri=True)) as db:
        with closing(sqlite3.connect(args.backup_dir / args.database.name)) as backup:
            db.backup(backup)
        with tempfile.NamedTemporaryFile(dir=item_table.parent, delete=False) as staged:
            staged.write(content)
        temporary = Path(staged.name)
        try:
            shutil.copymode(item_table, temporary)
            apply_database(db)
            temporary.replace(item_table)
        finally:
            temporary.unlink(missing_ok=True)
    print("Prepared GM Weapon Lapisia (95003) and GM Armor Lapisia (95008).")


if __name__ == "__main__":
    main()
