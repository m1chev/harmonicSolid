// Copyright (C) 2026 Robert Edward Grant (https://robertedwardgrant.com/)
// All rights reserved. Original concept by Robert Edward Grant.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package main

import "fmt"

// HarmonicSolid is a polyhedron generated from a GrantPolytope.
type HarmonicSolid struct {
	Polytope       *GrantPolytope
	V, E, F        float64
	FaceType       int
	FacesPerVertex float64 // 0 means not applicable
	Curvature      string
}

// NewHarmonicSolid computes the topological properties of the solid.
func NewHarmonicSolid(p *GrantPolytope) *HarmonicSolid {
	s := &HarmonicSolid{Polytope: p}
	s.V = p.A + 2*p.B + p.C
	s.FaceType = p.FaceType()
	k := float64(s.FaceType)
	V := s.V
	s.F = 2 * (V - 2) / (k - 2)
	s.E = k * s.F / 2

	if s.FaceType == 3 {
		s.FacesPerVertex = 3 * s.F / s.V
		switch {
		case s.FacesPerVertex < 6:
			s.Curvature = "positive"
		case s.FacesPerVertex == 6:
			s.Curvature = "zero"
		default:
			s.Curvature = "negative"
		}
	}
	return s
}

// EulerCheck returns V - E + F (should equal 2 for convex polyhedra).
func (s *HarmonicSolid) EulerCheck() float64 {
	return s.V - s.E + s.F
}

// Summary returns a formatted multi-line string of all properties.
func (s *HarmonicSolid) Summary() string {
	p := s.Polytope
	curvature := s.Curvature
	if curvature == "" {
		curvature = "N/A"
	}
	return fmt.Sprintf(
		"  triangle:  (%.6g, %.6g, %.6g)\n"+
			"  factors:   (%.6g, %.6g)\n"+
			"  V:         %.6g\n"+
			"  E:         %.6g\n"+
			"  F:         %.6g\n"+
			"  face_type: %d\n"+
			"  theta_deg: %.6f\n"+
			"  ratio:     %.6f\n"+
			"  CF:        %v\n"+
			"  euler:     %.6g\n"+
			"  curvature: %s",
		p.A, p.B, p.C,
		p.F1, p.F2,
		s.V, s.E, s.F,
		s.FaceType,
		p.ThetaDegrees(),
		p.SelfSimilarRatio(),
		p.ContinuedFraction(6),
		s.EulerCheck(),
		curvature,
	)
}
