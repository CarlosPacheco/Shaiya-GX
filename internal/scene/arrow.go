package scene

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// ArrowModel loads the official loose 3DO/DDS pair once, shared by all shots.
func (s *Assets) ArrowModel() (*Part, error) {
	if p := s.itemParts["physical:arrow"]; p != nil {
		return p, nil
	}
	vertices, indices, err := ArrowGeometry(s.Arc.ReadFile)
	if err != nil {
		return nil, err
	}
	p := &Part{Mesh: render.NewMesh(vertices, indices), Tex: s.modelTexture(ArrowTexture), Alpha: true}
	if s.itemParts == nil {
		s.itemParts = map[string]*Part{}
	}
	s.itemParts["physical:arrow"] = p
	return p, nil
}

// ArrowTexture is the diffuse resource paired with the original arrow mesh.
const ArrowTexture = "Item/DDS/arrow.dds"

// ArrowGeometry decodes the original mesh independently of the renderer.
func ArrowGeometry(read func(string) ([]byte, error)) ([]render.Vertex, []uint32, error) {
	raw, err := read("Item/3DO/arrow.3DO")
	if err != nil {
		return nil, nil, err
	}
	obj, err := world.Parse3DO(raw)
	if err != nil {
		return nil, nil, err
	}
	vertices := make([]render.Vertex, len(obj.Vertices))
	for i, v := range obj.Vertices {
		vertices[i] = render.Vertex{Pos: render.V3(v.Pos), Normal: render.V3(v.Normal), UV: v.UV}
	}
	indices := make([]uint32, 0, len(obj.Faces)*3)
	for _, f := range obj.Faces {
		for _, i := range f {
			indices = append(indices, uint32(i))
		}
	}
	return vertices, indices, nil
}
