package model

import (
	"encoding/binary"
	"reflect"
	"testing"
)

func TestParse3DCV444(t *testing.T) {
	var raw []byte
	raw = binary.LittleEndian.AppendUint32(raw, 444)
	raw = binary.LittleEndian.AppendUint32(raw, 4)
	raw = append(raw, make([]byte, 4*64)...)
	raw = binary.LittleEndian.AppendUint32(raw, 3)
	for range 3 {
		raw, _ = binary.Append(raw, binary.LittleEndian, [6]float32{1, 2, 3, .25, .125, .625})
		raw = append(raw, 1, 2, 3, 0)
		raw, _ = binary.Append(raw, binary.LittleEndian, [5]float32{0, 1, 0, .5, .75})
	}
	raw = binary.LittleEndian.AppendUint32(raw, 1)
	raw, _ = binary.Append(raw, binary.LittleEndian, [3]uint16{0, 1, 2})

	m, err := Parse3DC(raw)
	if err != nil {
		t.Fatal(err)
	}
	want := SkinVertex{
		Pos: [3]float32{1, 2, 3}, Weight: .25, SecondWeight: .125, ThirdWeight: .625,
		Bones: [3]uint8{1, 2, 3}, Normal: [3]float32{0, 1, 0}, UV: [2]float32{.5, .75},
	}
	if len(m.Bones) != 4 || !reflect.DeepEqual(m.Vertices, []SkinVertex{want, want, want}) ||
		!reflect.DeepEqual(m.Faces, [][3]uint16{{0, 1, 2}}) {
		t.Fatalf("wrong v444 layout: %+v", m)
	}
	if _, err := Parse3DC(raw[:len(raw)-1]); err == nil {
		t.Fatal("accepted truncated v444 mesh")
	}
}
