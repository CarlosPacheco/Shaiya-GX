#!/usr/bin/env python3
"""Reject game assets, local runtime files and recognizable secrets before publishing.

Checks the staged source tree, and optionally every reachable history blob.
Only reports paths, never the contents of a potential credential.
"""
import argparse
import hashlib
import json
from pathlib import PurePosixPath
import re
import subprocess

from item_sdata import RETIRED_STACK_CSV

GAME_SUFFIXES = {'.sah', '.saf', '.sdata', '.exe', '.dll', '.dds', '.tga', '.bmp',
                 '.3dc', '.3do', '.smod', '.ani', '.wld', '.svmap', '.wav', '.mp3', '.ogg',
                 '.png', '.jpg', '.jpeg', '.gif', '.webp', '.eft', '.3de', '.mlt',
                 '.sqlite', '.db', '.pem', '.key', '.pcap', '.packetlog', '.zip', '.7z'}
LOCAL_DIRS = {'work', 'build', 'logs', 'runtime', 'data'}
DOCUMENTATION_IMAGES = {
    'docs/wiki/media/samples/3dc.png',
    'docs/wiki/media/samples/3de.png',
    'docs/wiki/media/samples/3do.png',
    'docs/wiki/media/samples/alt.png',
    'docs/wiki/media/samples/ani.png',
    'docs/wiki/media/samples/bmp.png',
    'docs/wiki/media/samples/cfg.png',
    'docs/wiki/media/samples/client-json.png',
    'docs/wiki/media/samples/ctl.png',
    'docs/wiki/media/samples/cur.png',
    'docs/wiki/media/samples/dat.png',
    'docs/wiki/media/samples/dds.png',
    'docs/wiki/media/samples/dg.png',
    'docs/wiki/media/samples/eft.png',
    'docs/wiki/media/samples/ini.png',
    'docs/wiki/media/samples/itm.png',
    'docs/wiki/media/samples/jpg.png',
    'docs/wiki/media/samples/json.png',
    'docs/wiki/media/samples/lua.png',
    'docs/wiki/media/samples/mani.png',
    'docs/wiki/media/samples/mlt.png',
    'docs/wiki/media/samples/mon.png',
    'docs/wiki/media/samples/ogg.png',
    'docs/wiki/media/samples/otf.png',
    'docs/wiki/media/samples/pc.png',
    'docs/wiki/media/samples/png.png',
    'docs/wiki/media/samples/saf.png',
    'docs/wiki/media/samples/sah.png',
    'docs/wiki/media/samples/sdata.png',
    'docs/wiki/media/samples/seff.png',
    'docs/wiki/media/samples/server-ini.png',
    'docs/wiki/media/samples/smod.png',
    'docs/wiki/media/samples/sqlite.png',
    'docs/wiki/media/samples/tga.png',
    'docs/wiki/media/samples/ttf.png',
    'docs/wiki/media/samples/txt.png',
    'docs/wiki/media/samples/vani.png',
    'docs/wiki/media/samples/wav.png',
    'docs/wiki/media/samples/wld.png',
    'docs/wiki/media/samples/wtr.png',
    'docs/wiki/media/dungeon-render.png',
    'docs/wiki/media/login-world-effects.png',
    'docs/wiki/media/svmap-map-1.png',
    'screenshot.png',
}
# The shipped NPC/quest SQL baseline is larger than the source limit.
# Pin the exact distributed blob for both staged and historical checks.
NPC_QUEST_SEED = 'internal/npcquest/seed.sql'
NPC_QUEST_SEED_SHA256 = '09e5c678f69bdcd4a338df0d6a0272506e89d9a2619735524bec27e3f33de465'
# Approve only these retired image blobs when checking Git history.
HISTORICAL_IMAGES = {
    'gallery/2026-11-13-character-selection.png': '12c44e67276dafdd0a484ab47438d90473f90b4f',
    'gallery/2026-11-13-in-game.png': '558283bae108310ccff849521ca2a76155294f47',
    'gallery/2026-11-13-login.png': '9053136a8889190e0369df02ae913952e6fd384a',
    'gallery/2026-11-29-character-selection.png': 'f67d2ba0ad6a13645ee4c83352988a2a76b38768',
    'gallery/2026-11-29-in-game.png': 'c5e9ba89b0a54953e1a1c30b11ad3b9154de85a0',
    'gallery/2026-11-29-login.png': 'a4b0d128bdc3f3fa2574926c913cd45d1ebb20a0',
    'docs/wiki/media/samples/gxcol.png': '24e4ecec809f23742ee41bbd5ee3050c7aa549ad',
    'docs/wiki/media/samples/gxnav.png': '9ddc08509c9828783ca079f9947824445a9c58da',
    'docs/wiki/media/samples/gxphysics.png': 'dcff5380cb3ec77c4990f1a94549b7a630c9fff4',
}

SECRETS = [re.compile(rb'-----BEGIN (?:RSA |EC |OPENSSH |DSA )?PRIVATE KEY-----'),
           re.compile(rb'\bgh[pousr]_[A-Za-z0-9]{30,}\b'),
           re.compile(rb'\bgithub_pat_[A-Za-z0-9_]{40,}\b'),
           re.compile(rb'\bAKIA[A-Z0-9]{16}\b')]


def git(*args):
    return subprocess.check_output(['git', *args])


def forbidden(path, historical=False):
    p = PurePosixPath(path)
    if not historical and p.name.casefold() == RETIRED_STACK_CSV:
        return True
    # Explicitly distributed server fixtures and historical authored artwork. This does
    # not permit personal runtime copies, client archives or build artifacts.
    if historical and path == 'server/cmd/gx_server/icon.png':
        return False  # Former authored icon is allowed only in existing history.
    if path in DOCUMENTATION_IMAGES or path == 'internal/audio/testdata/tone.ogg':
        return False
    if p.parts[:2] == ('server', 'data'):
        return (p.suffix.lower() in {'.sah', '.saf', '.exe', '.dll', '.pem', '.key', '.env'}
                or p.name.startswith('.') or p.name.endswith(('-wal', '-shm')))
    return (p.suffix.lower() in GAME_SUFFIXES or p.parts[0] in LOCAL_DIRS
            or any(part in {'runtime', '.local', 'build', 'out', 'logs'} for part in p.parts[:-1])
            or p.name == '.env' or p.name.startswith('.env.') or p.name.endswith('.env')
            or p.name in {'shaiya-go.toml', 'runtime.env'})


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--history', action='store_true')
    args = parser.parse_args()
    blobs = {}
    errors = []
    font_files = {}
    try:
        font_manifest = json.loads(git('show', ':resources/fonts/pack.json'))
        font_files = {'resources/fonts/' + name: value for name, value in font_manifest['files'].items()}
    except subprocess.CalledProcessError:
        pass
    staged_fonts = {}

    for record in git('ls-files', '--stage', '-z').split(b'\0'):
        if not record:
            continue
        metadata, path = record.split(b'\t', 1)
        path = path.decode()
        mode, oid, stage = metadata.split()
        if stage != b'0':
            errors.append(f'unmerged path: {path}')
        if forbidden(path):
            errors.append(f'forbidden staged path: {path}')
        if path.startswith('resources/fonts/') and path != 'resources/fonts/pack.json':
            if path not in font_files:
                errors.append(f'unlisted font resource: {path}')
            staged_fonts[oid.decode()] = path
        if mode == b'100644' or mode == b'100755':
            blobs[oid.decode()] = path
    if args.history:
        for line in git('rev-list', '--objects', '--all').splitlines():
            oid, _, path = line.partition(b' ')
            if path:
                path = path.decode()
                if forbidden(path, historical=True) and HISTORICAL_IMAGES.get(path) != oid.decode():
                    errors.append(f'forbidden history path: {path}')
                blobs.setdefault(oid.decode(), path)
    reader = subprocess.Popen(['git', 'cat-file', '--batch'], stdin=subprocess.PIPE,
                              stdout=subprocess.PIPE)
    checked = 0
    try:
        for oid, path in blobs.items():
            reader.stdin.write((oid + '\n').encode())
            reader.stdin.flush()
            header = reader.stdout.readline().split()
            if len(header) != 3:
                errors.append(f'unreadable object: {path}')
                continue
            size = int(header[2])
            content = reader.stdout.read(size)
            reader.stdout.read(1)
            if header[1] != b'blob':
                continue
            checked += 1
            if oid in staged_fonts:
                expected = font_files.get(staged_fonts[oid], {})
                if size != expected.get('bytes') or hashlib.sha256(content).hexdigest() != expected.get('sha256'):
                    errors.append(f'font resource checksum mismatch: {path}')
            approved_image = path in DOCUMENTATION_IMAGES or HISTORICAL_IMAGES.get(path) == oid
            if size > (33_554_432 if path.startswith('resources/fonts/') and PurePosixPath(path).suffix.lower() in {'.ttf', '.otf'} else 67_108_864 if path.startswith('server/data/') else 8_388_608 if approved_image else 1_048_576):
                approved_seed = (path == NPC_QUEST_SEED
                                 and hashlib.sha256(content).hexdigest() == NPC_QUEST_SEED_SHA256)
                if not approved_seed:
                    errors.append(f'oversized source blob: {path}')
            if any(pattern.search(content) for pattern in SECRETS):
                errors.append(f'potential secret: {path}')
    finally:
        reader.stdin.close()
        reader.wait()
    if errors:
        raise SystemExit('\n'.join(sorted(set(errors))))
    print(f'Publication check passed: {checked} source/history blobs; only approved server fixtures; no client archives, local runtime files or recognizable secrets.')


if __name__ == '__main__':
    main()
