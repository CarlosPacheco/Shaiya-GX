#!/usr/bin/env python3
"""Validate the redistributable external font resources before packaging."""
import argparse
import hashlib
import json
from pathlib import Path, PurePosixPath
from tempfile import TemporaryDirectory
from urllib.request import urlopen
from zipfile import ZipFile

ROOT = Path(__file__).resolve().parents[1]
LOCK = ROOT / 'tools/font_pack.lock.json'
CACHE = ROOT / '.local/font-packs'


def ensure(archive=None):
    """Fetch or import the pinned archive and return its installation directory."""
    lock = json.loads(LOCK.read_text(encoding='utf-8'))
    cached = CACHE / lock['sha256']
    fonts = cached / 'fonts'
    if archive is None and cached.exists():
        validate(fonts)
        return fonts
    CACHE.mkdir(parents=True, exist_ok=True)
    with TemporaryDirectory(dir=CACHE) as temporary:
        stage = Path(temporary)
        if archive is None:
            archive = stage / 'fonts.zip'
            remaining = lock['bytes']
            with urlopen(lock['url'], timeout=60) as response, archive.open('wb') as output:
                while chunk := response.read(min(1 << 20, remaining + 1)):
                    remaining -= len(chunk)
                    if remaining < 0:
                        raise ValueError('font archive exceeds its pinned size')
                    output.write(chunk)
        with archive.open('rb') as source:
            if archive.stat().st_size != lock['bytes'] or hashlib.file_digest(source, 'sha256').hexdigest() != lock['sha256']:
                raise ValueError('font archive checksum mismatch')
            source.seek(0)
            candidate = stage / 'pack'
            unpacked = candidate / 'fonts'
            with ZipFile(source) as package:
                package.extractall(unpacked)
        validate(unpacked)
        try:
            candidate.rename(cached)
        except OSError:
            if not cached.is_dir():
                raise
            validate(fonts)
    return fonts


def remove_readmes(directory):
    """Remove font documentation and update the staged inventory."""
    manifest_path = directory / 'pack.json'
    manifest = json.loads(manifest_path.read_text())
    readmes = [name for name in manifest['files'] if PurePosixPath(name).name == 'README.md']
    for name in readmes:
        (directory / name).unlink(missing_ok=True)
        del manifest['files'][name]
    if readmes:
        manifest_path.write_text(json.dumps(manifest, indent=2) + '\n', encoding='utf-8')


def validate(directory):
    directory = Path(directory)
    manifest = json.loads((directory / 'pack.json').read_text())
    if manifest['version'] != 1:
        raise ValueError('unsupported font pack version')
    files = manifest['files']
    actual = {p.relative_to(directory).as_posix() for p in directory.rglob('*') if p.is_file()}
    if actual != set(files) | {'pack.json'}:
        raise ValueError('font pack file inventory mismatch')
    for name, expected in files.items():
        relative = PurePosixPath(name)
        if relative.is_absolute() or '..' in relative.parts:
            raise ValueError('unsafe font resource path')
        data = (directory / name).read_bytes()
        if len(data) != expected['bytes'] or hashlib.sha256(data).hexdigest() != expected['sha256']:
            raise ValueError('font resource checksum mismatch: ' + name)
    for name in ('ui.ttf', 'fonts.json', 'Tahoma-NOTICE.txt', 'LGPL-2.1-or-later.txt',
                 'unicode/LICENSE-OFL.txt', 'unicode/COPYRIGHTS.txt'):
        if name not in files:
            raise ValueError('missing font/license: ' + name)
    coverage = json.loads((directory / 'fonts.json').read_text())
    for name in [coverage['primary']] + [f['file'] for f in coverage['fallbacks']]:
        if not name.startswith('fonts/') or name[6:] not in files:
            raise ValueError('font coverage references an absent resource')
    return manifest


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--archive', type=Path, help='import a copy of the pinned archive for offline use')
    args = parser.parse_args()
    print(ensure(args.archive))
