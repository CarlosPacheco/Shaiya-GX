package sdata

import (
	"encoding/binary"
	"testing"
)

func TestCostumeIDsAndNativeSelectors(t *testing.T) {
	b := binary.LittleEndian.AppendUint32(nil, 2)
	for _, v := range []uint16{7, 300, 0, 5, 6, 4242, 8, 2, 0, 1, 2, 3, 777, 4} {
		b = binary.LittleEndian.AppendUint16(b, v)
	}
	rows, err := ParseCostumes(b)
	if err != nil || rows[7] != (CostumeParts{300, 0, 5, 6, 8}) || rows[2] != (CostumeParts{0, 1, 2, 3, 4}) {
		t.Fatalf("decoded costumes = %+v, %v", rows, err)
	}
	if _, err := ParseCostumes(b[:len(b)-1]); err == nil {
		t.Fatal("accepted truncated table")
	}
	binary.LittleEndian.PutUint16(b[18:], 7)
	if _, err := ParseCostumes(b); err == nil {
		t.Fatal("accepted duplicate ID")
	}
}
