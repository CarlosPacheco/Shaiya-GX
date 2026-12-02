package render

// WorldFrame describes the scene camera, weather and animation clock.
type WorldFrame struct {
	Eye                            V3
	View, Projection               M4
	SkyProjection                  M4
	Fog                            V3
	FogStart, FogEnd               float32
	Overcast                       float32
	Underwater                     bool
	WaterEffects                   bool
	SurfaceFog                     V3
	SurfaceFogStart, SurfaceFogEnd float32
	Elapsed                        float64
	DT                             float64
	MapEffects                     bool
}
