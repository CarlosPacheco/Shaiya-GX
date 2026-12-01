#!/usr/bin/env python3
"""Validate/export English repository wiki sources. Publication is explicit."""
import argparse
from pathlib import Path
import re
import subprocess

ROOT = Path(__file__).resolve().parents[1]
SOURCE = ROOT / 'docs/wiki'
NAMES = {
    'chat-parity.md': 'Chat-Controls', 'native-typography.md': 'Native-Typography', 'user-options.md': 'User-Options', 'revolver.md': 'Revolver',
    'auction-house.md': 'Auction-House', 'teleport-runes.md': 'Teleport-Runes',
    'map-rules.md': 'Map-Rules', 'monster-sizes.md': 'Monster-Sizes', 'gx-studio.md': 'GX-Studio',
    'group-loot.md': 'Group-Loot',
    'mounts.md': 'Mounts', 'fall-damage.md': 'Fall-Damage',
    'goddess-blessing.md': 'Goddess-Blessing',
    'obelisks.md': 'Obelisks',
    'movement-speed.md': 'Movement-Speed', 'attack-speed.md': 'Attack-Speed',
    'cape-physics.md': 'Cape-Physics',
    'combat-stats.md': 'Combat-Stats',
    'README.md': 'Home', 'quests-and-map.md': 'Quests-and-Map', 'stealth-and-gm-protection.md': 'Stealth-and-GM-Protection', 'elements.md': 'Elements', 'blacksmith.md': 'Blacksmith',
    'item-effects.md': 'Item-Effects', 'gm-commands.md': 'GM-Commands',
    'item-data.md': 'Item-Data', 'recreation-and-loot.md': 'Recreation-and-Loot',
    'item-mall.md': 'Item-Mall', 'server-operations.md': 'Server-Operations',
    'architecture.md': 'Architecture', 'building-and-testing.md': 'Building-and-Testing',
    'data-formats.md': 'Data-Formats',
    'format-world.md': 'Format-World',
    'format-models-effects.md': 'Format-Models-and-Effects',
    'format-media.md': 'Format-Media',
    'format-tables.md': 'Format-Client-Tables',
    'format-server.md': 'Format-Server',
    'protocol.md': 'Protocol',
    'interface.md': 'Interface', 'weapon-effects.md': 'Weapon-Effects',
    'client-portable.md': 'Client-Portable', 'troubleshooting.md': 'Troubleshooting',
    'server-architecture.md': 'Server-Architecture',
    'server-packages.md': 'Server-Packages',
    'server-storage.md': 'Server-Storage',
    'server-security.md': 'Server-Security',
    'game-packets.md': 'Game-Packets',
    'server-protocol.md': 'Server-Protocol',
    'server-opcodes.md': 'Server-Opcodes',
    'server-codecs.md': 'Server-Codecs',
    'server-reference-infrastructure.md': 'Server-Reference-Infrastructure',
    'server-reference-storage.md': 'Server-Reference-Storage',
    'server-reference-world.md': 'Server-Reference-World',
    'protocol-characters.md': 'Protocol-Characters',
    'protocol-actions.md': 'Protocol-Actions',
    'protocol-targets.md': 'Protocol-Targets',
    'protocol-combat.md': 'Protocol-Combat',
    'protocol-mobs.md': 'Protocol-Mobs',
    'protocol-services.md': 'Protocol-Services',
    'protocol-quests.md': 'Protocol-Quests',
    'protocol-trade.md': 'Protocol-Trade',
    'protocol-groups.md': 'Protocol-Groups',
    'protocol-guilds.md': 'Protocol-Guilds',
    'protocol-chat.md': 'Protocol-Chat',
    'protocol-social.md': 'Protocol-Social',
    'protocol-mall.md': 'Protocol-Mall',
    'protocol-extensions.md': 'Protocol-Extensions',
    'protocol-authentication.md': 'Protocol-Authentication',
}
# References inherited from repository guides now point to their Wiki pages.
ALIASES = {'server.md': 'server-operations.md', 'gm.md': 'gm-commands.md',
           'cash-catalog.md': 'item-mall.md', 'building.md': 'building-and-testing.md',
           'weapon-enchantments.md': 'weapon-effects.md'}
LINK = re.compile(r'`[^`]*`|\[([^\]]+)\]\(([^)]+)\)')

def export(destination):
    destination.mkdir(parents=True, exist_ok=True)
    for filename, title in NAMES.items():
        source = SOURCE / filename
        def replace(match):
            label, target = match.groups()
            if target is None:
                return match.group(0)
            if target.startswith(('https:', 'http:', '#', 'mailto:')):
                return match.group(0)
            raw, sep, anchor = target.partition('#')
            name = Path(raw).name
            name = ALIASES.get(name, name)
            image = match.start() > 0 and match.string[match.start()-1] == '!'
            if name in NAMES and not image:
                return f'[{label}]({NAMES[name]}{sep}{anchor})'
            resolved = (source.parent / raw).resolve()
            # Copied repository guides retain their original relative paths.
            if not resolved.exists():
                for base in (ROOT/'docs', ROOT):
                    candidate = (base/raw).resolve()
                    if candidate.exists():
                        resolved = candidate
                        break
            if not resolved.exists() or not resolved.is_relative_to(ROOT):
                raise ValueError(f'{source.name}: unresolved link {target}')
            repository_path = resolved.relative_to(ROOT).as_posix()
            if image:
                if not resolved.is_file():
                    raise ValueError(f'{source.name}: image is not a file: {target}')
                return f'[{label}](https://raw.githubusercontent.com/Spelunkern/Shaiya-GX/main/{repository_path})'
            if repository_path.startswith('docs/wiki/'):
                raise ValueError(f'Unmapped wiki page: {repository_path}')
            return f'[{label}](https://github.com/Spelunkern/Shaiya-GX/blob/main/{repository_path}{sep}{anchor})'
        content = LINK.sub(replace, source.read_text())
        (destination / (title+'.md')).write_text(content)
    sidebar = ['## Shaiya GX', '', '[Home](Home)', '']
    packet_pages = {'game-packets.md', 'protocol.md', 'server-protocol.md', 'server-opcodes.md', 'server-codecs.md'}
    packet_pages.update(name for name in NAMES if name.startswith('protocol-'))
    server_pages = {name for name in NAMES if name.startswith('server-') and name != 'server-operations.md'}
    server_pages -= packet_pages
    format_pages = {
        'data-formats.md': 'All data formats',
        'format-world.md': 'World and map art',
        'format-models-effects.md': 'Models, animation and effects',
        'format-media.md': 'Images, audio, fonts and archives',
        'format-tables.md': 'Client tables and configuration',
        'format-server.md': 'Server data and maps',
    }
    regular = [title for name, title in NAMES.items()
               if title != 'Home' and name not in server_pages | packet_pages and name not in format_pages]
    sidebar.extend(['### File formats', ''])
    sidebar.extend(f'- [{label}]({NAMES[name]})' for name, label in format_pages.items())
    sidebar.append('')
    sidebar.extend(['### Game packets', '', '- [Game packets](Game-Packets)',
                    '- [Complete opcode index](Server-Opcodes)', '- [Wire conventions and session phases](Server-Protocol)',
                    '- [Protocol notes](Protocol)', '- [Shared codec appendix](Server-Codecs)', '',
                    '### Guides', ''])
    sidebar.extend(f'- [{title.replace("-", " ")}]({title})' for title in regular)
    sidebar.extend(['', '### Server development reference', ''])
    sidebar.extend(f'- [{title.replace("-", " ")}]({title})' for name, title in NAMES.items() if name in server_pages)
    (destination/'_Sidebar.md').write_text('\n'.join(sidebar)+'\n')
    (destination/'_Footer.md').write_text('Current GX development behavior. Released binaries may lag behind this reference. [Repository](https://github.com/Spelunkern/Shaiya-GX) · [Home](Home)\n')
    print(f'Exported {len(NAMES)} pages, sidebar and footer to {destination}')

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--checkout', required=True, type=Path, help='Existing cloned Wiki repository')
    parser.add_argument('--push', action='store_true', help='Explicitly commit and push exported documentation')
    args = parser.parse_args()
    if not (args.checkout/'.git').is_dir():
        parser.error('--checkout must be a cloned Git repository')
    remote = subprocess.check_output(['git', '-C', str(args.checkout), 'remote', 'get-url', 'origin'], text=True).strip()
    if remote not in ('https://github.com/Spelunkern/Shaiya-GX.wiki.git', 'git@github.com:Spelunkern/Shaiya-GX.wiki.git'):
        parser.error('Refusing to export into a different repository')
    export(args.checkout)
    if args.push:
        subprocess.run(['git', '-C', str(args.checkout), 'add', '--', '*.md'], check=True)
        changed = subprocess.run(['git', '-C', str(args.checkout), 'diff', '--cached', '--quiet']).returncode
        if changed == 1:
            # A fresh Wiki clone has no identity when the main checkout keeps
            # it in its own config; reuse that one.
            for key in ('user.name', 'user.email'):
                own = subprocess.run(['git', '-C', str(args.checkout), 'config', key], capture_output=True, text=True).stdout.strip()
                main = subprocess.run(['git', '-C', str(ROOT), 'config', key], capture_output=True, text=True).stdout.strip()
                if not own and main:
                    subprocess.run(['git', '-C', str(args.checkout), 'config', key, main], check=True)
            subprocess.run(['git', '-C', str(args.checkout), 'commit', '-m', 'Update Shaiya GX documentation and protocol reference'], check=True)
            subprocess.run(['git', '-C', str(args.checkout), 'push', 'origin', 'HEAD'], check=True)
        elif changed != 0:
            raise RuntimeError('Cannot inspect staged wiki changes')

if __name__ == '__main__':
    main()
