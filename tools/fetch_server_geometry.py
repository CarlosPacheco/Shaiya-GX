#!/usr/bin/env python3
"""Install the pinned server physics resources used by native release builds."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import shutil
import tarfile
import tempfile
import time
import urllib.error
import urllib.request

ROOT = Path(__file__).resolve().parents[1]
URL = ('https://github.com/Spelunkern/Shaiya-GX/releases/download/'
       'gx-geometry-rules3-20261129/gx-server-geometry-rules3.tar.gz')
SHA256 = '02c6435d6444546e498053d527cb199f8c19916a49f4706d081ba43aeebcf102'
MANIFESTS_SHA256 = 'bf246be32e05ff9377b35532f3603812ccf23d9e42202a7abe185132ceed834e'
MOB_DUNGEON_URL = ('https://github.com/Spelunkern/Shaiya-GX/releases/download/'
                   'gx-geometry-rules3-20261129/gx-mob-dungeons.tar.gz')
MOB_DUNGEON_SHA256 = 'b08c2ea38740443c418295ad4b8892e35b5a37a5aaf28b7487164e22f5681d30'
MOB_DUNGEON_MANIFESTS_SHA256 = 'dbdc076a6ee1a697e60a86dfad30c2711bc5c8cb66282c4f78d67482cafdcc87'
COLLISION_RULES_VERSION = 3  # internal/mapnav.CollisionRulesVersion


def digest(path):
    with path.open('rb') as stream:
        return hashlib.file_digest(stream, 'sha256').hexdigest()


def manifest_digest(catalog, manifests):
    canonical = json.dumps([catalog, manifests], sort_keys=True, separators=(',', ':'))
    return hashlib.sha256(canonical.encode('utf-8')).hexdigest()


def read_manifests(directory):
    catalog = json.loads((directory / 'catalog.json').read_text())
    maps = catalog.get('maps', [])
    if (catalog.get('version') != 1 or not maps
            or any(type(map_id) is not int or not 0 <= map_id <= 65535 for map_id in maps)
            or maps != sorted(set(maps))):
        raise ValueError('Invalid server physics catalog')
    manifests = [json.loads((directory / f'{map_id}.manifest.json').read_text())
                 for map_id in maps]
    return catalog, manifests


def validate(directory, *, require_pin=True):
    catalog, manifests = read_manifests(directory)
    maps = catalog['maps']
    for map_id, manifest in zip(maps, manifests):
        if (manifest.get('version'), manifest.get('map_id'), manifest.get('player_physics')) != (1, map_id, 1):
            raise ValueError(f'Incompatible physics generation: {map_id}')
        rules = manifest.get('collision_rules')
        if rules != COLLISION_RULES_VERSION:
            raise ValueError(f'Map {map_id} uses collision rules {rules}; '
                             f'GX Server requires {COLLISION_RULES_VERSION}. Rebuild the geometry catalog.')
    if require_pin and manifest_digest(catalog, manifests) != MANIFESTS_SHA256:
        raise ValueError(f'{directory} contains a different physics generation. '
                         'Install the pinned generation into a fresh directory.')
    for map_id, manifest in zip(maps, manifests):
        for extension in ('gxnav', 'gxcol', 'gxphysics'):
            name = f'{map_id}.{extension}'
            if digest(directory / name) != manifest['files'].get(name):
                raise ValueError(f'Physics checksum mismatch: {name}')
    return catalog, manifests


def validate_dungeon_mobs(directory, *, require_pin=True):
    catalog, manifests = validate(directory, require_pin=False)
    if require_pin and manifest_digest(catalog, manifests) != MOB_DUNGEON_MANIFESTS_SHA256:
        raise ValueError('Unexpected dungeon mob physics generation')
    return catalog, manifests


def unpack(archive, temporary, url, checksum):
    if archive is None:
        archive = temporary / 'download.tar.gz'
        for attempt in range(8):
            try:
                with urllib.request.urlopen(url, timeout=120) as response, archive.open('wb') as target:
                    shutil.copyfileobj(response, target)
                break
            except (urllib.error.URLError, TimeoutError):
                if attempt == 7:
                    raise
                time.sleep(15)
    if digest(archive) != checksum:
        raise ValueError('Pinned physics archive checksum mismatch')
    with tarfile.open(archive, 'r:gz') as source:
        members = source.getmembers()
        allowed = re.compile(r'geometry/(?:catalog\.json|\d+\.(?:manifest\.json|gxnav|gxcol|gxphysics))\Z')
        if sum(member.size for member in members) > 1536 * 1024 * 1024:
            raise ValueError('Oversized physics archive')
        for member in members:
            if member.isdir() and member.name == 'geometry':
                continue
            if not member.isfile() or not allowed.fullmatch(member.name):
                raise ValueError(f'Unexpected physics archive member: {member.name}')
            target = temporary / member.name
            target.parent.mkdir(parents=True, exist_ok=True)
            with source.extractfile(member) as stream, target.open('xb') as output:
                shutil.copyfileobj(stream, output)
    return temporary / 'geometry'


def install(destination, archive=None):
    if destination.exists():
        validate(destination)
        print('Existing server physics verified; no files replaced.', flush=True)
        return
    destination.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix='.gx-geometry-', dir=destination.parent) as temporary:
        staged = unpack(archive, Path(temporary), URL, SHA256)
        validate(staged)
        staged.rename(destination)
    print('Installed the pinned server physics catalog.', flush=True)


def install_dungeon_mobs(destination, archive=None):
    if destination.exists():
        validate_dungeon_mobs(destination)
        print('Existing dungeon mob physics verified.', flush=True)
        return
    with tempfile.TemporaryDirectory(prefix='.gx-mob-dungeons-', dir=destination.parent) as temporary:
        staged = unpack(archive, Path(temporary), MOB_DUNGEON_URL, MOB_DUNGEON_SHA256)
        validate_dungeon_mobs(staged)
        staged.rename(destination)
    print('Installed the pinned dungeon mob physics catalog.', flush=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--destination', type=Path, default=ROOT / 'server/data/geometry')
    parser.add_argument('--archive', type=Path, help='Use an already downloaded pinned archive')
    parser.add_argument('--mob-archive', type=Path, help='Use an already downloaded dungeon mob archive')
    args = parser.parse_args()
    install(args.destination.resolve(), args.archive)
    install_dungeon_mobs(args.destination.resolve() / 'mob-dungeons', args.mob_archive)
