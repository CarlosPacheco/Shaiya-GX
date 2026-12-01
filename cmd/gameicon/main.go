// gameicon copies the application icon of an original Game.exe into a loose
// GX data folder: data/Game.ico (the original icon group) and
// data/icon/<size>.png for each size, which the client uses as its window
// icon and launchers can use on disk. The icon is client artwork and stays in
// the user's data folder, never in the repository.
package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"
)

const (
	rtIcon      = 3
	rtGroupIcon = 14
)

type resource struct {
	kind, id uint32
	data     []byte
}

func resources(path string) ([]resource, error) {
	f, err := pe.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	s := f.Section(".rsrc")
	if s == nil {
		return nil, errors.New("no resource section")
	}
	raw, err := s.Data()
	if err != nil {
		return nil, err
	}
	u16 := func(o uint32) uint32 { return uint32(binary.LittleEndian.Uint16(raw[o:])) }
	u32 := func(o uint32) uint32 { return binary.LittleEndian.Uint32(raw[o:]) }
	var out []resource
	var walk func(dir uint32, depth int, kind, id uint32) error
	walk = func(dir uint32, depth int, kind, id uint32) error {
		if int(dir)+16 > len(raw) {
			return errors.New("bad resource directory")
		}
		n := u16(dir+12) + u16(dir+14)
		for i := uint32(0); i < n; i++ {
			e := dir + 16 + i*8
			name, off := u32(e), u32(e+4)
			switch depth {
			case 0:
				kind = name
			case 1:
				id = name
			}
			if off&0x80000000 != 0 {
				if err := walk(off&0x7fffffff, depth+1, kind, id); err != nil {
					return err
				}
				continue
			}
			rva, size := u32(off), u32(off+4)
			start := rva - s.VirtualAddress
			if int(start+size) > len(raw) {
				return errors.New("resource outside section")
			}
			out = append(out, resource{kind, id, raw[start : start+size]})
		}
		return nil
	}
	return out, walk(0, 0, 0, 0)
}

// decodeIcon reads one icon image: PNG, or a DIB with an AND mask.
func decodeIcon(b []byte) (image.Image, error) {
	if bytes.HasPrefix(b, []byte("\x89PNG")) {
		return png.Decode(bytes.NewReader(b))
	}
	if len(b) < 40 {
		return nil, errors.New("short icon image")
	}
	le := binary.LittleEndian
	header := le.Uint32(b)
	w, h := int(int32(le.Uint32(b[4:]))), int(int32(le.Uint32(b[8:])))/2
	bits := int(le.Uint16(b[14:]))
	colors := int(le.Uint32(b[32:]))
	if colors == 0 && bits <= 8 {
		colors = 1 << bits
	}
	palette := b[header:]
	pixels := palette[colors*4:]
	stride := ((w*bits + 31) / 32) * 4
	maskStride := ((w + 31) / 32) * 4
	mask := pixels[stride*h:]
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		row := pixels[(h-1-y)*stride:]
		mrow := mask[(h-1-y)*maskStride:]
		for x := range w {
			var c color.NRGBA
			switch bits {
			case 32:
				p := row[x*4:]
				c = color.NRGBA{p[2], p[1], p[0], p[3]}
			case 24:
				p := row[x*3:]
				c = color.NRGBA{p[2], p[1], p[0], 255}
			case 8:
				p := palette[int(row[x])*4:]
				c = color.NRGBA{p[2], p[1], p[0], 255}
			default:
				return nil, fmt.Errorf("unsupported %d-bit icon", bits)
			}
			if bits != 32 && mrow[x/8]&(0x80>>(x%8)) != 0 {
				c.A = 0
			}
			img.SetNRGBA(x, y, c)
		}
	}
	return img, nil
}

func main() {
	exe := flag.String("exe", "", "original Game.exe")
	data := flag.String("data", "", "output folder for Game.ico and icon/<size>.png")
	icoPath := flag.String("ico", "", "with -syso: icon file to embed")
	syso := flag.String("syso", "", "write a Windows amd64 resource object for this icon")
	flag.Parse()
	if *syso != "" {
		raw, err := os.ReadFile(*icoPath)
		if err == nil {
			raw, err = iconObject(raw)
		}
		if err == nil {
			err = os.WriteFile(*syso, raw, 0644)
		}
		if err != nil {
			log.Fatal(err)
		}
		return
	}
	if *exe == "" || *data == "" {
		log.Fatal("usage: gameicon -exe Game.exe -data /path/to/folder | gameicon -ico Game.ico -syso rsrc_windows_amd64.syso")
	}
	list, err := resources(*exe)
	if err != nil {
		log.Fatal(err)
	}
	icons := map[uint32][]byte{}
	var group []byte
	for _, r := range list {
		switch r.kind {
		case rtIcon:
			icons[r.id] = r.data
		case rtGroupIcon:
			if group == nil {
				group = r.data
			}
		}
	}
	if group == nil {
		log.Fatal("Game.exe has no icon group")
	}
	count := int(binary.LittleEndian.Uint16(group[4:]))
	var ico bytes.Buffer
	ico.Write([]byte{0, 0, 1, 0, byte(count), byte(count >> 8)})
	var body bytes.Buffer
	best := map[int]image.Image{}
	depth := map[int]int{}
	for i := range count {
		e := group[6+14*i:]
		id := uint32(binary.LittleEndian.Uint16(e[12:]))
		img := icons[id]
		if img == nil {
			log.Fatalf("missing icon image %d", id)
		}
		ico.Write(e[:8])
		binary.Write(&ico, binary.LittleEndian, uint32(len(img)))
		binary.Write(&ico, binary.LittleEndian, uint32(6+16*count+body.Len()))
		body.Write(img)
		size, bits := int(e[0]), int(binary.LittleEndian.Uint16(e[6:]))
		if size == 0 {
			size = 256
		}
		if bits > depth[size] {
			if decoded, err := decodeIcon(img); err == nil {
				best[size], depth[size] = decoded, bits
			}
		}
	}
	ico.Write(body.Bytes())
	dir := filepath.Join(*data, "icon")
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(*data, "Game.ico"), ico.Bytes(), 0644); err != nil {
		log.Fatal(err)
	}
	for size, img := range best {
		var out bytes.Buffer
		if err := png.Encode(&out, img); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d.png", size)), out.Bytes(), 0644); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("Wrote %s and %d sizes in %s\n", filepath.Join(*data, "Game.ico"), len(best), dir)
}

// iconObject builds a COFF object whose .rsrc section holds the icon as
// RT_ICON images 1..n and RT_GROUP_ICON 1 (English), for the Go linker.
func iconObject(ico []byte) ([]byte, error) {
	le := binary.LittleEndian
	if len(ico) < 6 || le.Uint16(ico[2:]) != 1 {
		return nil, errors.New("not an icon file")
	}
	count := int(le.Uint16(ico[4:]))
	var images [][]byte
	group := []byte{0, 0, 1, 0, byte(count), byte(count >> 8)}
	for i := range count {
		e := ico[6+16*i:]
		size, offset := le.Uint32(e[8:]), le.Uint32(e[12:])
		if int(offset+size) > len(ico) {
			return nil, errors.New("icon entry outside file")
		}
		images = append(images, ico[offset:offset+size])
		group = append(group, e[:12]...)
		group = le.AppendUint16(group, uint16(i+1))
	}
	type leaf struct {
		kind, id uint32
		data     []byte
	}
	var leaves []leaf
	for i, img := range images {
		leaves = append(leaves, leaf{rtIcon, uint32(i + 1), img})
	}
	leaves = append(leaves, leaf{rtGroupIcon, 1, group})
	kinds := []uint32{rtIcon, rtGroupIcon}
	// Layout: root dir, type dirs, id dirs, language dirs, data entries, data.
	dirSize := func(n int) int { return 16 + 8*n }
	rootAt := 0
	typeAt := map[uint32]int{}
	at := rootAt + dirSize(len(kinds))
	for _, k := range kinds {
		n := 0
		for _, l := range leaves {
			if l.kind == k {
				n++
			}
		}
		typeAt[k] = at
		at += dirSize(n)
	}
	idAt := make([]int, len(leaves))
	for i := range leaves {
		idAt[i] = at
		at += dirSize(1)
	}
	entryAt := make([]int, len(leaves))
	for i := range leaves {
		entryAt[i] = at
		at += 16
	}
	dataAt := make([]int, len(leaves))
	for i, l := range leaves {
		at = (at + 7) &^ 7
		dataAt[i] = at
		at += len(l.data)
	}
	rsrc := make([]byte, (at+7)&^7)
	dir := func(off, ids int) {
		le.PutUint16(rsrc[off+14:], uint16(ids))
	}
	entry := func(off, i int, id uint32, target int, subdir bool) {
		e := off + 16 + 8*i
		le.PutUint32(rsrc[e:], id)
		v := uint32(target)
		if subdir {
			v |= 0x80000000
		}
		le.PutUint32(rsrc[e+4:], v)
	}
	dir(rootAt, len(kinds))
	for i, k := range kinds {
		entry(rootAt, i, k, typeAt[k], true)
		n := 0
		for j, l := range leaves {
			if l.kind == k {
				entry(typeAt[k], n, l.id, idAt[j], true)
				n++
			}
		}
		dir(typeAt[k], n)
	}
	var relocs []uint32
	for i, l := range leaves {
		dir(idAt[i], 1)
		entry(idAt[i], 0, 0x409, entryAt[i], false)
		le.PutUint32(rsrc[entryAt[i]:], uint32(dataAt[i]))
		le.PutUint32(rsrc[entryAt[i]+4:], uint32(len(l.data)))
		relocs = append(relocs, uint32(entryAt[i]))
		copy(rsrc[dataAt[i]:], l.data)
	}
	const headers = 20 + 40
	relocAt := headers + len(rsrc)
	symAt := relocAt + 10*len(relocs)
	var out bytes.Buffer
	w := func(v any) { binary.Write(&out, le, v) }
	w(uint16(0x8664)) // AMD64
	w(uint16(1))
	w(uint32(0))
	w(uint32(symAt))
	w(uint32(1))
	w(uint16(0))
	w(uint16(0))
	out.WriteString(".rsrc\x00\x00\x00")
	w(uint32(0))
	w(uint32(0))
	w(uint32(len(rsrc)))
	w(uint32(headers))
	w(uint32(relocAt))
	w(uint32(0))
	w(uint16(len(relocs)))
	w(uint16(0))
	w(uint32(0x40000040)) // initialized data, readable
	out.Write(rsrc)
	for _, r := range relocs {
		w(r)
		w(uint32(0))
		w(uint16(3)) // IMAGE_REL_AMD64_ADDR32NB
	}
	out.WriteString(".rsrc\x00\x00\x00")
	w(uint32(0))
	w(int16(1))
	w(uint16(0))
	out.WriteByte(3) // IMAGE_SYM_CLASS_STATIC
	out.WriteByte(0)
	w(uint32(4)) // empty string table
	return out.Bytes(), nil
}
