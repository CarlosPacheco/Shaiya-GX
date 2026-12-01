#!/usr/bin/env python3
"""Generate GX's OpenGL 3.3 bindings with the upstream glow tool."""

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
HELPERS = {'GoStr', 'Init', 'InitWithProcAddrFunc', 'LoadClipControlExtension', 'LoadDebugExtension', 'DrawIndexedPlacement', 'Ptr', 'Str', 'Strs'}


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
    wrappers_source = (PACKAGE / 'objects.go').read_text()
    symbols.update(re.findall(r'(?<![.\w])([A-Z][A-Za-z0-9_]*)\(', wrappers_source))
    symbols.update(re.findall(r'\b[A-Z][A-Z0-9_]+\b', wrappers_source))
    wrappers = set(re.findall(r'^func (\w+)\(', wrappers_source, re.M))
    return symbols - HELPERS - wrappers


def validate_commands(spec, requested):
    commands = {'glClipControl', 'glDebugMessageCallback'}
    for feature in ElementTree.parse(spec).getroot().findall('feature'):
        version = tuple(map(int, feature.get('number').split('.')))
        if feature.get('api') != 'gl' or version > (3, 3):
            continue
        for requirement in feature:
            if requirement.get('profile') not in (None, 'core'):
                continue
            names = {item.get('name') for item in requirement.findall('command')}
            if requirement.tag == 'require':
                commands.update(names)
            elif requirement.tag == 'remove':
                commands.difference_update(names)
    unsupported = set(requested) - commands
    if unsupported:
        raise SystemExit('Commands outside the OpenGL 3.3 renderer: ' + ', '.join(sorted(unsupported)))


def main():
    symbols = used_symbols()
    if not symbols:
        raise SystemExit('No OpenGL symbols found')
    symbols.update(('ClipControl', 'DebugMessageCallback', 'DeleteVertexArrays'))
    symbols.add('TRUE')  # glow uses GL_TRUE for GLboolean return values.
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
        validate_commands(xml / 'spec/gl.xml', restriction['Functions'])
        overloads = xml / 'overload/gl.xml'
        tree = ElementTree.parse(overloads)
        for name in ('MultiDrawElements', 'MultiDrawElementsBaseVertex'):
            overload = ElementTree.SubElement(tree.getroot(), 'overload', {
                'name': f'gl{name}',
                'overloadName': f'{name}WithOffsets',
            })
            params = ElementTree.SubElement(overload, 'parameterChanges')
            offsets = ElementTree.SubElement(params, 'change', {'index': '3'})
            ElementTree.SubElement(offsets, 'type', {'signature': 'const uintptr_t *'})
        overload = ElementTree.SubElement(tree.getroot(), 'overload', {
            'name': 'glDrawElementsInstanced',
            'overloadName': 'DrawElementsInstancedWithOffset',
        })
        params = ElementTree.SubElement(overload, 'parameterChanges')
        offset = ElementTree.SubElement(params, 'change', {'index': '3'})
        ElementTree.SubElement(offset, 'type', {'signature': 'uintptr_t'})
        tree.write(overloads)
        subset = tmp / 'symbols.json'
        subset.write_text(json.dumps(restriction))
        generated = tmp / 'gl'
        subprocess.run([
            'go', 'run', GLOW, 'generate', '-api', 'gl', '-version', '3.3', '-profile', 'core',
            '-xml', str(xml), '-tmpl', str(glow / 'tmpl'), '-out', str(generated),
            '-addext', '^GL_(KHR_debug|ARB_clip_control)$', '-restrict', str(subset),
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
        content = content.replace('func DeleteVertexArrays(', 'func deleteVertexArrays(')
        marker = 'func InitWithProcAddrFunc(getProcAddr func(name string) unsafe.Pointer) error {'
        content = content.replace(marker, marker + '\n\tvertexLayouts = make(map[uint32]*vertexLayout)')
        for command in ('ClipControl', 'DebugMessageCallback'):
            pointer = 'gp' + command
            content = re.sub(r'\t' + pointer + r' = [^\n]*\n', '', content, count=1)
        # Combine offset, VAO and draw for the hot effect submission.
        preamble = """// static void glowDrawIndexedPlacement(GPUNIFORM1I uniform, GPBINDVERTEXARRAY bind, GPDRAWELEMENTS draw,
//                                      GPDRAWELEMENTSINSTANCED instanced, GLint uniformLocation, GLint first,
//                                      GLuint vao, GLenum kind, GLsizei count, GLsizei instances) {
//   uniform(uniformLocation, first);
//   bind(vao);
//   if (instances == 1) {
//     draw(0x0004, count, kind, NULL); // GL_TRIANGLES
//   } else {
//     instanced(0x0004, count, kind, NULL, instances);
//   }
// }
"""
        content = content.replace('import "C"', preamble + 'import "C"', 1)
        content += """
// LoadClipControlExtension is called only after the driver advertises GL_ARB_clip_control.
func LoadClipControlExtension(resolve func(string) unsafe.Pointer) bool {
    gpClipControl = C.GPCLIPCONTROL(resolve("glClipControl"))
    return gpClipControl != nil
}

// LoadDebugExtension is called only when KHR_debug output is requested and available.
func LoadDebugExtension(resolve func(string) unsafe.Pointer) bool {
    gpDebugMessageCallback = C.GPDEBUGMESSAGECALLBACK(resolve("glDebugMessageCallback"))
    return gpDebugMessageCallback != nil
}
// DrawIndexedPlacement selects the placement offset and draws a triangle mesh.
func DrawIndexedPlacement(location, first int32, vao, kind uint32, count, instances int32) {
	C.glowDrawIndexedPlacement(gpUniform1i, gpBindVertexArray, gpDrawElements, gpDrawElementsInstanced,
		C.GLint(location), C.GLint(first), C.GLuint(vao), C.GLenum(kind), C.GLsizei(count), C.GLsizei(instances))
}
"""
        package.write_text(content)
        subprocess.run(['gofmt', '-w', str(package)], check=True)
        shutil.copytree(generated, PACKAGE, dirs_exist_ok=True)
        shutil.copyfile(glow / 'LICENSE', PACKAGE / 'LICENSE')


if __name__ == '__main__':
    main()
