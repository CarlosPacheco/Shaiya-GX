#!/usr/bin/env python3
"""Generate the common Wiki's server API and protocol reference from Go ASTs.

Run after sourcing tools/go-env.sh. --check fails if committed pages drift.
Only source declarations are inspected: no runtime, assets or database is read.
"""
import argparse
from collections import defaultdict
import json
from pathlib import Path, PurePosixPath
import re
import subprocess

ROOT = Path(__file__).resolve().parents[1]
PREFIX = 'github.com/Spelunkern/Shaiya-GX/'
WIKI = ROOT / 'docs/wiki'
FAMILIES = {
    'characters': ('Characters and account selection', {0x01}),
    'actions': ('Character actions and transport', {0x02}),
    'targets': ('Targets, ground objects and world time', {0x03, 0x04}),
    'combat': ('Combat, skills and character resources', {0x05}),
    'mobs': ('Monsters and NPCs', {0x06, 0x0E}),
    'services': ('Shops, storage and blacksmith', {0x07, 0x08, 0xB1}),
    'quests': ('Quest lifecycle', {0x09}),
    'trade': ('Player exchange and personal markets', {0x0A, 0x23}),
    'groups': ('Party, raid and group resources', {0x0B, 0x0C}),
    'guilds': ('Guilds and guild storage', {0x0D}),
    'chat': ('Chat and legacy administration', {0x11, 0xF1, 0xF5, 0xF7}),
    'social': ('Relics, friends and PvP rewards', {0x21, 0x22, 0x24, 0x25}),
    'mall': ('Item Mall and account points', {0x26}),
    'extensions': ('GX protocol extensions', {0x7F}),
    'authentication': ('Login and world handshakes', {0xA1, 0xA2, 0xA3}),
}
PURPOSES = {
 'ai': 'Embedded/default Lua catalog, actor state machines, host API contract, bounded script execution and optional editable catalog loading.',
 'admin': 'Local account creation/password reset and private TLS provisioning; never a public admin endpoint.',
 'config': 'Validated environment policy, optional atomic runtime.env parsing, paths and SQLite DSN.',
 'control': 'Terminal process lifecycle, executable-scoped status/stop, detached launch and safe database initialization.',
 'controlplane': 'Loopback health/metrics, authenticated shutdown, optional protected profiling and private PID/executable descriptors.',
 'crypto': 'Legacy login RSA/HMAC, AES-CTR and expanded world XOR compatibility; authenticated remote protection belongs to TLS.',
 'db': 'All authoritative SQLite access, definitions, migrations, guarded economy transactions and crash/session ownership.',
 'filelock': 'OS-released cross-process startup/ownership locks for Linux and Windows.',
 'logx': 'Concurrent structured JSON logs, session tags, bounded file rotation and opt-in debug output.',
 'netx': 'Server TCP/TLS admission, keepalive, bounded frame parsing, rate limiting and ordered bounded output.',
 'packet': 'Server opcode constants and explicit little-endian frame writer; no Go struct layout on the wire.',
 'password': 'Versioned Argon2id hashing/verification, bounded workers, legacy upgrade and normalized failure work.',
 'scheduler': 'Single cancellable serial simulation timeline, deterministic stepping and duration/delay histograms.',
 'session': 'Atomic single-use login-to-world SQLite handoffs, random identities and credential-version validation.',
 'telemetry': 'Bounded registry of atomic counters/gauges and duration histograms in Prometheus text format.',
 'world': 'Authoritative realm, sessions, maps, actors, game rules, protocol adapters and commit-before-publication application actions.',
 'gx_console': 'Terminal start/shutdown controls plus local account and TLS administration commands.',
 'gx_login': 'Login handshake, bounded credential verification, handoff creation, server selection and diagnostics.',
 'gx_world': 'World bootstrap/lease, definition/map loading, owned scheduler, bounded sessions and graceful storage shutdown.',
 'gx_mapbuild': 'Offline collision/navigation generation from locally owned loose assets; not a runtime network service.',
}

def key(record):
    return str(PurePosixPath(record['path']).parent) + '.' + record['name']

def link(record, label=None):
    return f"[{label or record.get('name') or PurePosixPath(record['path']).name}](../../{record['path']}#L{record['line']})"

def code(value):
    return '`' + value.replace('|', '&#124;').replace('\n', ' ') + '`'

def unique(records):
    return list({(r['path'], r['line']): r for r in records}.values())

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check', action='store_true')
    args = parser.parse_args()
    records = json.loads(subprocess.check_output(['go', 'run', 'tools/server_reference_ast.go'], cwd=ROOT))
    prod = [r for r in records if not r['path'].endswith('_test.go')]
    funcs = defaultdict(list)
    for r in prod:
        if r['kind'] == 'func':
            funcs[key(r)].append(r)
    constants = {}
    declarations = defaultdict(list)
    for r in prod:
        if r['kind'] != 'const':
            continue
        is_opcode = r.get('signature') == 'Opcode' or (r['path'] == 'internal/authwire/credentials.go' and r['name'] == 'Opcode')
        try:
            value = int(r.get('value', ''), 0)
        except ValueError:
            if is_opcode:
                raise ValueError(f"Cannot resolve opcode constant {key(r)}: {r.get('value', '')}")
            continue
        constants[key(r)] = value
        if is_opcode:
            declarations[value].append(r)
    def evaluate(expr):
        expr = expr.removeprefix(PREFIX)
        if expr in constants:
            return constants[expr]
        try:
            return int(expr, 0)
        except ValueError:
            cast = re.fullmatch(r'(?:packet|proto)\.Opcode\((.*?)\)', expr)
            if cast:
                packages = {'proto': 'internal/proto', 'packet': 'server/internal/packet',
                            'authwire': 'internal/authwire'}
                prefix, dot, name = cast[1].partition('.')
                if dot and prefix in packages:
                    return constants.get(packages[prefix]+'.'+name)
                return evaluate(cast[1])
            return None
    writers, receivers, client_receivers, codecs = (defaultdict(list) for _ in range(4))
    adapter_layouts = defaultdict(list)
    known = set(declarations)
    def call_target(record, expression):
        target = expression.removeprefix(PREFIX)
        if target.startswith('.'):
            target = str(PurePosixPath(record['path']).parent) + target
        return target

    def add_builder(op, record):
        known.add(op)
        (writers if record['path'].startswith('server/') else codecs)[op].append(record)

    def opcode_arg(record, expression):
        # Casts allow world methods to use a shared proto.Opcode argument.
        expr = re.sub(r'^(?:packet|proto)\.Opcode\((.*)\)$', r'\1', expression)
        return record.get('opcodeArgs', {}).get(expr.rsplit('.', 1)[-1])

    constructors = defaultdict(list)
    for r in prod:
        if r['kind'] != 'func':
            continue
        for expression in r.get('ops', []):
            op = evaluate(expression)
            if op is not None and 0x100 <= op <= 0xFFFF:
                add_builder(op, r)
            else:
                index = opcode_arg(r, expression)
                if index is not None:
                    constructors[key(r)].append((index, r))
    calls = [r for r in prod if r['kind'] == 'call' and r.get('ops')]
    # Follow wrappers such as duelByte -> duelPacket -> packet.New.
    changed = True
    while changed:
        changed = False
        for r in calls:
            candidates = constructors.get(call_target(r, r['value']), ())
            for index, _ in list(candidates):
                if index >= len(r['ops']):
                    continue
                for caller in funcs[key(r)]:
                    forwarded = opcode_arg(caller, r['ops'][index])
                    if forwarded is not None and (forwarded, caller) not in constructors[key(r)]:
                        constructors[key(r)].append((forwarded, caller))
                        changed = True
    for r in calls:
        for index, constructor in constructors.get(call_target(r, r['value']), ()):
            if index < len(r['ops']):
                op = evaluate(r['ops'][index])
                if op is not None and 0x100 <= op <= 0xFFFF:
                    add_builder(op, constructor)

    for r in prod:
        if r['kind'] not in ('case', 'guard'):
            continue
        name, path, tag = r['name'], r['path'], r.get('signature', '').lower()
        if 'op' not in tag:
            continue
        dest = None
        if path == 'server/internal/world/dispatch.go' and name == 'dispatch':
            dest = receivers
        elif path.startswith('server/internal/world/') and name.startswith('handle'):
            dest = receivers
        elif path == 'server/cmd/gx_login/main.go' and name == 'frame':
            dest = receivers
        elif path.startswith(('internal/game/', 'internal/session/', 'internal/app/')):
            dest = client_receivers
        if dest is None:
            continue
        for expr in r.get('ops', []):
            op = evaluate(expr)
            if op is None or not 0x100 <= op <= 0xFFFF:
                continue
            known.add(op)
            dest[op].append(r)
            for call in r.get('calls', []):
                target = call_target(r, call)
                for fn in funcs.get(target, []):
                    if fn['path'].startswith('internal/proto/'):
                        codecs[op].append(fn)
                    elif dest is receivers and fn['name'].startswith('handle'):
                        if fn.get('wire') or re.search(r'\bp\[|\bframe\[|\blen\((p|frame)\)', fn['source']):
                            adapter_layouts[op].append(fn)
                        for nested in fn.get('calls', []):
                            for decoder in funcs.get(call_target(fn, nested), []):
                                if decoder['path'].startswith('internal/proto/'):
                                    codecs[op].append(decoder)
                    elif dest is client_receivers and path.startswith('internal/app/') and fn['path'].startswith('internal/app/'):
                        for nested in fn.get('calls', []):
                            for decoder in funcs.get(call_target(fn, nested), []):
                                if decoder['path'].startswith('internal/proto/'):
                                    codecs[op].append(decoder)
    # The pre-encryption handshake is an if-guard, not a switch case.
    for op, path, name in [(0xA101, 'server/cmd/gx_login/main.go', 'frame'), (0xA301, 'server/internal/world/session.go', 'frame')]:
        for r in prod:
            if r['kind'] == 'func' and r['path'] == path and r['name'] == name:
                receivers[op].append(r)
    # Login reads by expected opcode rather than using the gameplay reducer.
    session_codecs = {
        0xA101: ('authenticate', 'DecodeLoginHello'),
        0xA102: ('authenticate', 'DecodeLoginResult'),
        0xA201: ('authenticate', 'DecodeServerList'),
        0xA202: ('SelectServer', 'DecodeSelectServer'),
        0xA301: ('DialWorldContext', 'DecodeWorldHandshake'),
    }
    for op, (endpoint, decoder) in session_codecs.items():
        client_receivers[op].extend(funcs['internal/session.'+endpoint])
        codecs[op].extend(funcs['internal/proto.'+decoder])

    # Result writers that reuse the opcode parameter instead of a literal.
    for op in (0x0219, 0x021A):
        writers[op].extend(funcs['server/internal/world.handlePvPReward'])
    for r in prod:
        if r['kind'] == 'func' and r['path'] == 'internal/authwire/credentials.go':
            codecs[0x7F12].append(r)
    family_of = {}
    for op in sorted(known):
        for family, (_, groups) in FAMILIES.items():
            if op >> 8 in groups:
                family_of[op] = family
                break
        if op not in family_of:
            raise ValueError(f'Unclassified opcode 0x{op:04X}; extend FAMILIES')
    behavior = {}
    for row in (ROOT / 'tools/packet_behavior.tsv').read_text(encoding='utf-8').splitlines():
        number, explanation = row.split('\t', 1)
        op = int(number, 16)
        if op in behavior or not explanation.strip():
            raise ValueError(f'Duplicate or empty packet explanation for 0x{op:04X}')
        behavior[op] = explanation
    if known != behavior.keys():
        missing = ', '.join(f'0x{op:04X}' for op in sorted(known - behavior.keys()))
        obsolete = ', '.join(f'0x{op:04X}' for op in sorted(behavior.keys() - known))
        raise ValueError(f'Packet explanations out of sync. Missing: {missing}. Obsolete: {obsolete}.')

    def related_opcode(match):
        number = match[0]
        op = int(number, 16)
        if op not in family_of:
            return code(number)
        return f'[{number}](protocol-{family_of[op]}.md#opcode-{op:04x})'

    outputs = {}
    header = '> Generated from Go source by `tools/generate_server_reference.py`; do not edit by hand.\n'
    index = ['# Complete opcode catalog', '', header,
        'This catalog covers every typed opcode declaration in the shared/client and server codecs, plus literal opcodes found in live opcode switches and serializers. It documents the current GX implementation, not every opcode in every historical Shaiya client. Unknown fields keep their source names. A declaration alone is not evidence of a working endpoint.', '',
        'Read [wire conventions and session phases](server-protocol.md) first. The family pages include exact serializer/decoder declarations, including conditional and repeated fields, with links to the request handlers and client reducers. Server gameplay validation is described in [server architecture](server-architecture.md).', '',
        '**Evidence legend:** C→S means a direct server receive case/handshake was found; S→C means a server packet builder was found; client receive means a reducer case or login session reader was found. A dash means no direct mapping in this inventory, not proof of absence. Generic forwarding and helper-based decoding are linked through source, and may not yield a direct mapping. Numeric opcodes are normalized before stack-width handling.', '',
        '| Opcode | Names / family reference | C→S | S→C | Client receive |', '|---|---|---|---|---|']
    for op in sorted(known):
        names = sorted({r['name'] for r in declarations[op]}) or ['Literal opcode']
        family = family_of[op]
        index.append(f"| `0x{op:04X}` | [{', '.join(names)}](protocol-{family}.md#opcode-{op:04x}) | {'yes' if receivers[op] else '—'} | {'yes' if writers[op] else '—'} | {'yes' if client_receivers[op] else '—'} |")
    index += ['', f'Inventory: **{len(known)} numeric opcodes**, **{sum(len(v) for v in declarations.values())} typed declarations**, **{len(FAMILIES)} families**.', '', 'Regenerate with `python3 tools/generate_server_reference.py`; verify freshness with `--check`. The generator parses source for both operating systems and tests are excluded from implementation evidence. Source links track main; use Git history when comparing older binaries.', '']
    outputs['server-opcodes.md'] = '\n'.join(index)
    overview = ['# Game packets', '', header,
        f'This reference covers **{len(known)} GX opcodes** in **{len(FAMILIES)} families**, from login through live world traffic.',
        'Each entry describes the packet’s purpose in GX and links the code for its payload, processing and client behavior. The same numeric opcode can have separate request and response bodies or different meanings in different session phases.', '',
        '- [Complete numeric index](server-opcodes.md) for lookup by hexadecimal opcode or source name.',
        '- [Wire conventions and session phases](server-protocol.md) for framing, byte order, encryption boundaries and stack-width rules.',
        '- [Shared codec appendix](server-codecs.md) for nested records and shared readers.', '',
        '## Packet families', '',
        '| Family | Opcodes |', '|---|---:|']
    for family, (title, _) in FAMILIES.items():
        count = sum(value == family for value in family_of.values())
        overview.append(f'| [{title}](protocol-{family}.md) | {count} |')
    overview += ['', '## Reading an entry', '',
        'The purpose describes how GX uses the opcode. The endpoint links distinguish request handling, server emission and client processing. Payload excerpts retain branches, repeated rows and delegated parsing. The ordered wire operations provide a quick scan of field names and primitive widths where the source supplies them.', '',
        'A declared legacy opcode can have no GX endpoint. In that case the entry identifies the declaration and any available compatibility evidence. Consult the linked source for dynamically selected response opcodes and variants.', '']
    outputs['game-packets.md'] = '\n'.join(overview)
    proto_types = [r for r in prod if r['kind'] == 'type' and r['path'].startswith('internal/proto/')]
    for family, (title, _) in FAMILIES.items():
        lines = [f'# Protocol: {title}', '', header, '[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)', '',
            'Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.', '']
        family_ops = sorted(op for op in known if family_of[op] == family)
        lines += ['## On this page', '', '| Opcode | Source name |', '|---|---|']
        for op in family_ops:
            names = ', '.join(sorted({r['name'] for r in declarations[op]})) or 'Literal opcode'
            lines.append(f'| [`0x{op:04X}`](#opcode-{op:04x}) | {names} |')
        lines.append('')
        for op in family_ops:
            names = sorted({r['name'] for r in declarations[op]}) or ['Literal opcode']
            purpose = re.sub(r'\b0x[0-9a-fA-F]{4}\b', related_opcode, behavior[op])
            lines += [f'## Opcode {op:04x}', '', f'**`0x{op:04X}` — {", ".join(names)}**', '', purpose, '']
            if declarations[op]:
                lines += ['Declarations: '+', '.join(link(r, f"{r['package']}.{r['name']}") for r in declarations[op])+'.', '']
                docs = list(dict.fromkeys(r.get('doc','').strip() for r in declarations[op] if r.get('doc','').strip() and not r['doc'].startswith('Opcodes.')))
                if docs:
                    lines += ['Source notes: '+ ' '.join(docs).replace('\n',' '), '']
            for label, rows in [('C→S receive adapters', receivers[op]), ('S→C serializers', writers[op]), ('Client receive paths', client_receivers[op])]:
                rows = unique(rows)
                lines += [f'**{label}:** '+(', '.join(link(r, f"{r['name']} ({r['path']})") for r in rows) if rows else 'no direct mapping found; inspect source before assuming support or direction.') , '']
            layouts = unique(writers[op] + codecs[op] + adapter_layouts[op])
            branches = unique([r for r in receivers[op] + client_receivers[op] if r['kind'] in ('case', 'guard')])
            if layouts:
                lines += ['### Wire layouts and validation', '', 'These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.', '']
                types_done=set()
                for fn in layouts:
                    lines += [f'<details><summary>{fn["name"]} — {fn["path"]}</summary>', '', link(fn, 'Source definition'), '']
                    wire = fn.get('wire', [])
                    if wire:
                        lines += ['**Field operations in source order** — ' + ' → '.join(code(field) for field in wire) + '.', '']
                    lines += ['```go', fn['source'], '```', '']
                    for typ in proto_types:
                        if typ['path'] == fn['path'] and typ['name'] not in types_done and re.search(r'\b'+re.escape(typ['name'])+r'\b', fn['source']):
                            lines += ['```go', 'type '+typ['source'], '```', ''];types_done.add(typ['name'])
                    lines += ['</details>', '']
            if branches:
                lines += ['### Dispatch and client processing', '']
                for branch in branches:
                    lines += [f'<details><summary>{branch["name"]} — {branch["path"]}:{branch["line"]}</summary>',
                              '', link(branch, 'Source branch'), '', '```go', branch['source'], '```', '', '</details>', '']
            if not layouts and not branches:
                lines += ['The source inventory contains a declaration without a mapped payload codec or endpoint for this opcode.', '']
        outputs['protocol-'+family+'.md']='\n'.join(lines)
    # Every shared codec file is included once in the appendix, even if a dynamic
    # caller prevents precise opcode association. This avoids silent omissions.
    codec_files=sorted({r['path'] for r in prod if r['kind']=='file' and r['path'].startswith('internal/proto/')})
    lines=['# Shared codec appendix','',header,
        'Complete shared codec source inventory, including helper readers, nested row definitions and codecs without a statically mapped opcode. Each file lists types and function definitions. This closes gaps left by dynamic dispatch; it is not a claim that every declared packet is accepted by the server.', '',
        '[Opcode catalog](server-opcodes.md) · [Wire conventions](server-protocol.md)', '']
    for path in codec_files:
        if path.endswith('opcodes.go'):
            continue
        rows=[r for r in prod if r['path']==path and r['kind'] in ('type','func')]
        lines += [f'## {PurePosixPath(path).stem.replace("_"," ")}', '', link(next(r for r in prod if r['path']==path and r['kind']=='file'),path), '', '<details><summary>Types and codecs</summary>', '']
        for r in rows:
            lines += ['```go', ('type ' if r['kind']=='type' else '')+r['source'], '```', '']
        lines += ['</details>', '']
    outputs['server-codecs.md']='\n'.join(lines)
    # Complete file/symbol inventories for all server packages, including platform
    # alternatives; no build-dependent go list omissions.
    for section,title,select in [
        ('infrastructure','Infrastructure and command package API',lambda p:p.startswith('server/ai/') or p.startswith('server/cmd/') or p.startswith('server/internal/') and '/db/' not in p and '/world/' not in p),
        ('storage','SQLite package API',lambda p:p.startswith('server/internal/db/')),
        ('world','World package API',lambda p:p.startswith('server/internal/world/'))]:
        lines=[f'# {title}', '', header, '[Package responsibilities](server-packages.md) · [Server architecture](server-architecture.md)', '',
            'Every production Go file is listed, including OS-specific alternatives. Signatures include private helpers to make ownership and call boundaries inspectable. Declaration comments are source documentation, not an independent guarantee of behavior; the architecture guide explains transaction, concurrency and failure contracts.', '']
        files=sorted({r['path'] for r in prod if r['kind']=='file' and select(r['path'])})
        previous=''
        for path in files:
            pkg=str(PurePosixPath(path).parent)
            if pkg!=previous:
                lines += ['## '+pkg, '', PURPOSES.get(PurePosixPath(pkg).name,''), ''];previous=pkg
                tests=sorted({r['path'] for r in records if r['kind']=='file' and str(PurePosixPath(r['path']).parent)==pkg and r['path'].endswith('_test.go')})
                if tests:
                    lines += ['Tests: '+', '.join(f'[{PurePosixPath(t).name}](../../{t})' for t in tests)+'.', '']
            file=next(r for r in prod if r['path']==path and r['kind']=='file')
            lines += ['### '+PurePosixPath(path).name, '', link(file,path), '']
            if file.get('doc'):
                lines += [file['doc'].strip(), '']
            deps=sorted(x.removeprefix(PREFIX) for x in file.get('imports',[]) if x.startswith(PREFIX))
            if deps:
                lines += ['Direct GX dependencies: '+', '.join(code(d) for d in deps)+'.', '']
            rows=[r for r in prod if r['path']==path and r['kind'] in ('type','func','const','var')]
            lines += ['| Declaration | Responsibility / source comment |', '|---|---|']
            for r in rows:
                declaration = r.get('signature') if r['kind']=='func' else r['kind']+' '+r['name']
                if r['kind']=='const' and r.get('value'):
                    declaration += ' = '+r['value']
                if r['kind']=='var' and r.get('signature'):
                    declaration += ' '+r['signature']
                comment=r.get('doc','').strip().replace('\n',' ').replace('|','&#124;') or 'See the source definition and the subsystem ownership contract.'
                lines += [f'| {link(r,code(r["name"]))}<br>{code(declaration)} | {comment} |']
            lines += ['']
            types = [r for r in rows if r['kind'] == 'type']
            if types:
                lines += ['<details><summary>Type definitions and owned fields</summary>', '']
                for typ in types:
                    lines += ['```go', 'type '+typ['source'], '```', '']
                lines += ['</details>', '']
        outputs['server-reference-'+section+'.md']='\n'.join(lines)
    stale=[]
    for name,content in outputs.items():
        content=content.rstrip()+'\n'
        target=WIKI/name
        if args.check:
            if not target.exists() or target.read_text(encoding='utf-8')!=content:stale.append(name)
        else:target.write_text(content, encoding='utf-8', newline='\n')
    if stale:
        raise SystemExit('Outdated generated Wiki pages: '+', '.join(stale))
    print(f'{"Checked" if args.check else "Generated"} {len(outputs)} Wiki pages; {len(known)} opcodes; {len(codec_files)} codec files; {sum(r["kind"]=="file" and r["path"].startswith("server/") for r in prod)} server production files.')

if __name__=='__main__':
    main()
