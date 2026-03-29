package main

// SolidData holds the topological properties of a uniform polyhedron.
type SolidData struct {
	V, E, F  int
	FaceType int
}

var PlatonicSolids = map[string]SolidData{
	"Tetrahedron":  {V: 4, E: 6, F: 4, FaceType: 3},
	"Cube":         {V: 8, E: 12, F: 6, FaceType: 4},
	"Octahedron":   {V: 6, E: 12, F: 8, FaceType: 3},
	"Dodecahedron": {V: 20, E: 30, F: 12, FaceType: 5},
	"Icosahedron":  {V: 12, E: 30, F: 20, FaceType: 3},
}

var ArchimedeanSolids = map[string]SolidData{
	"Truncated Tetrahedron":       {V: 12, E: 18, F: 8},
	"Cuboctahedron":               {V: 12, E: 24, F: 14},
	"Truncated Cube":              {V: 24, E: 36, F: 14},
	"Truncated Octahedron":        {V: 24, E: 36, F: 14},
	"Rhombicuboctahedron":         {V: 24, E: 48, F: 26},
	"Truncated Cuboctahedron":     {V: 48, E: 72, F: 26},
	"Snub Cube":                   {V: 24, E: 60, F: 38},
	"Icosidodecahedron":           {V: 30, E: 60, F: 32},
	"Truncated Dodecahedron":      {V: 60, E: 90, F: 32},
	"Truncated Icosahedron":       {V: 60, E: 90, F: 32},
	"Rhombicosidodecahedron":      {V: 60, E: 120, F: 62},
	"Truncated Icosidodecahedron": {V: 120, E: 180, F: 62},
	"Snub Dodecahedron":           {V: 60, E: 150, F: 92},
}
