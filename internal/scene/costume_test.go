package scene

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
)

func TestCostumeRequiresEveryPartForThatBody(t *testing.T) {
	root := t.TempDir()
	write := func(name string, data []byte) {
		t.Helper()
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	table := binary.LittleEndian.AppendUint32(nil, 1)
	for _, v := range []uint16{9, 0, 0, 0, 0, 456, 0} {
		table = binary.LittleEndian.AppendUint16(table, v)
	}
	write("Item/DualLayerClothes.SData", table)
	mlt := []byte("MLT")
	for _, name := range []string{"part.3dc", "part.dds"} {
		mlt = binary.LittleEndian.AppendUint32(mlt, 1)
		mlt = binary.LittleEndian.AppendUint32(mlt, uint32(len(name)+1))
		mlt = append(mlt, name...)
		mlt = append(mlt, 0)
	}
	mlt = binary.LittleEndian.AppendUint32(mlt, 1)
	mlt = append(mlt, make([]byte, 12)...)
	for _, part := range []string{"upper", "hand", "lower", "foot", "helmet"} {
		write("Character/Human/humf_"+part+".MLT", mlt)
		if part != "hand" {
			write("Character/Human/huwf_"+part+".MLT", mlt)
		}
	}
	write("Character/Human/3DC/part.3dc", make([]byte, 4))
	write("Character/Human/DDS/part.dds", make([]byte, 4))
	arc, err := archive.OpenDirectory(root)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	assets := NewAssets(arc)
	base := Appearance{Hair: 3, Face: 4, ShowHelmet: false, Helmet: 6, Upper: 2}
	male := base
	assets.ApplyCostume(&male, 9)
	if !male.CostumeActive || male.Face != 4 || male.Hair != 3 || male.ShowHelmet || male.Upper != 2 {
		t.Fatalf("costume over base: %+v", male)
	}
	female := base
	female.Gender = 1
	want := female
	assets.ApplyCostume(&female, 9)
	assets.ApplyCostume(&female, 9)
	if female != want || len(assets.costumeLooks) != 2 {
		t.Fatalf("incomplete costume over base: %+v", female)
	}
}
