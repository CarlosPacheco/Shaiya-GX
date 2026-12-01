#!/usr/bin/env python3
"""Generate GX's OpenGL 4.5 bindings with the upstream glow tool."""

import json
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
from xml.etree import ElementTree


ROOT = Path(__file__).resolve().parents[1]
PACKAGE = ROOT / 'internal/render/gl'
IMPORT = 'github.com/Spelunkern/Shaiya-GX/internal/render/gl'
GLOW = 'github.com/go-gl/glow@v0.0.0-20260331232744-394d535962b3'
HELPERS = {'GoStr', 'Init', 'InitWithProcAddrFunc', 'Ptr', 'Str', 'Strs'}


# These commands have GX compatibility implementations in compatibility.go.
COMPAT_COMMANDS = set("""
BindTextureUnit BindTextures BlitNamedFramebuffer CheckNamedFramebufferStatus CompressedTextureSubImage2D CopyTextureSubImage2D CreateBuffers CreateFramebuffers CreateQueries CreateRenderbuffers CreateTextures CreateVertexArrays DeleteVertexArrays EnableVertexArrayAttrib GenerateTextureMipmap GetNamedBufferParameteri64v GetNamedBufferSubData GetNamedFramebufferParameteriv GetTextureSubImage NamedBufferData NamedBufferStorage NamedBufferSubData NamedFramebufferRenderbuffer NamedFramebufferTexture NamedRenderbufferStorage NamedRenderbufferStorageMultisample ProgramUniform1i TextureParameteri TextureStorage2D TextureSubImage2D VertexArrayAttribBinding VertexArrayAttribFormat VertexArrayAttribIFormat VertexArrayBindingDivisor VertexArrayElementBuffer VertexArrayVertexBuffer
""".split())


def used_symbols():
    symbols = set()
    binding_import = re.compile(r'^[ \t]*(?:import[ \t]+)?(?:(\w+)[ \t]+)?"' + re.escape(IMPORT) + r'"', re.M)
    for directory in (ROOT / 'cmd', ROOT / 'internal'):
        for path in directory.rglob('*.go'):
            if path.is_relative_to(PACKAGE):
                continue
            text = path.read_text()
            match = binding_import.search(text)
            if match:
                alias = match[1] or 'gl'
                symbols.update(re.findall(r'\b' + alias + r'\.([A-Z][a-zA-Z0-9_]*)', text))
    compat = (PACKAGE / 'compatibility.go').read_text()
    symbols.update(re.findall(r'\b(?:native)?([A-Z][A-Za-z0-9_]*)\(', compat))
    symbols.update(re.findall(r'\b[A-Z][A-Z0-9_]+\b', compat))
    return (symbols - HELPERS) | COMPAT_COMMANDS


def main():
    symbols = used_symbols()
    if not symbols:
        raise SystemExit('No OpenGL symbols found')
    symbols.add('TRUE')  # glow uses GL_TRUE for GLboolean return values.
    if 'MultiDrawElementsIndirectWithOffset' in symbols:
        symbols.remove('MultiDrawElementsIndirectWithOffset')
        symbols.add('MultiDrawElementsIndirect')
    symbols = {symbol.removesuffix('WithOffsets') for symbol in symbols}
    symbols = {symbol.removesuffix('WithOffset') for symbol in symbols}
    restriction = {
        'Enums': sorted('GL_' + symbol for symbol in symbols if symbol.isupper()),
        'Functions': sorted('gl' + symbol for symbol in symbols if not symbol.isupper()),
    }
    glow = Path(json.loads(subprocess.check_output(['go', 'mod', 'download', '-json', GLOW], cwd=ROOT))['Dir'])
    with tempfile.TemporaryDirectory(prefix='gx-gl-bindings-') as tmp:
        tmp = Path(tmp)
        xml = tmp / 'xml'
        shutil.copytree(glow / 'xml', xml, copy_function=shutil.copyfile)
        overloads = xml / 'overload/gl.xml'
        tree = ElementTree.parse(overloads)
        overload = ElementTree.SubElement(tree.getroot(), 'overload', {
            'name': 'glMultiDrawElementsIndirect',
            'overloadName': 'MultiDrawElementsIndirectWithOffset',
        })
        params = ElementTree.SubElement(overload, 'parameterChanges')
        offset = ElementTree.SubElement(params, 'change', {'index': '2'})
        ElementTree.SubElement(offset, 'type', {'signature': 'uintptr_t'})
        for name in ('MultiDrawElements', 'MultiDrawElementsBaseVertex'):
            overload = ElementTree.SubElement(tree.getroot(), 'overload', {
                'name': f'gl{name}',
                'overloadName': f'{name}WithOffsets',
            })
            params = ElementTree.SubElement(overload, 'parameterChanges')
            offsets = ElementTree.SubElement(params, 'change', {'index': '3'})
            ElementTree.SubElement(offsets, 'type', {'signature': 'const uintptr_t *'})
        tree.write(overloads)
        subset = tmp / 'symbols.json'
        subset.write_text(json.dumps(restriction))
        generated = tmp / 'gl'
        subprocess.run([
            'go', 'run', GLOW, 'generate', '-api', 'gl', '-version', '4.5', '-profile', 'core',
            '-xml', str(xml), '-tmpl', str(glow / 'tmpl'), '-out', str(generated),
            '-addext', '^GL_ARB_bindless_texture$', '-restrict', str(subset),
        ], cwd=ROOT, check=True)
        # An OpenGL buffer offset stays an integer until the generated C
        # overload. GX does not use the legacy Go integer-to-pointer helpers.
        conversions = generated / 'conversions.go'
        content = conversions.read_text().replace('\tcase reflect.Uintptr:\n\t\taddr = unsafe.Pointer(data.(uintptr))\n', '')
        start, end = content.index('// PtrOffset '), content.index('// Str takes ')
        # Keep the Go string alive while C reads its NUL-terminated bytes.
        content = content.replace(
            'header := (*reflect.StringHeader)(unsafe.Pointer(&str))\n\treturn (*uint8)(unsafe.Pointer(header.Data))',
            'return (*uint8)(unsafe.Pointer(unsafe.StringData(str)))',
        )
        conversions.write_text(content[:start] + content[end:])
        # glow already installs its C trampoline. Passing the Go function's
        # address adds a Go pointer to the C call without serving a purpose.
        package = generated / 'package.go'
        content = package.read_text().replace('(C.GLDEBUGPROC)(unsafe.Pointer(&callback))', 'nil')
        for name in sorted(COMPAT_COMMANDS):
            content = content.replace(f'func {name}(', f'func native{name}(')
        marker = 'func InitWithProcAddrFunc(getProcAddr func(name string) unsafe.Pointer) error {'
        content = content.replace(marker, marker + '\n\tcompatibility = false\n\treturn initCommands(getProcAddr, nil)\n}\n\n'
                                  'func initCommands(getProcAddr func(string) unsafe.Pointer, optional map[string]bool) error {')
        content = re.sub(r'if (gp\w+) == nil {\n(\s*)return errors.New\("(gl\w+)"\)',
                         r'if \1 == nil && !optional["\3"] {\n\2return errors.New("\3")', content)
        native = set()
        for feature in ElementTree.parse(xml / 'spec/gl.xml').getroot().findall('feature'):
            if feature.get('api') != 'gl' or tuple(map(int, feature.get('number').split('.'))) > (3, 3):
                continue
            for group in feature:
                if group.get('profile') not in (None, 'core'):
                    continue
                names = {command.get('name') for command in group.findall('command')}
                if group.tag == 'require':
                    native.update(names)
                elif group.tag == 'remove':
                    native.difference_update(names)
        loaded = set(re.findall(r'getProcAddr\("(gl\w+)"\)', content))
        content += '\nfunc DebugAvailable() bool { return gpDebugMessageCallback != nil }\n'
        content += '\nvar post33 = map[string]bool{\n'
        content += ''.join(f'\t"{name}": true,\n' for name in sorted(loaded - native))
        content += '}\n'
        package.write_text(content)
        shutil.copytree(generated, PACKAGE, dirs_exist_ok=True)
        shutil.copyfile(glow / 'LICENSE', PACKAGE / 'LICENSE')


if __name__ == '__main__':
    main()
