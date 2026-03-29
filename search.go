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

import (
	"fmt"
	"math"
	"sort"
)

// FindGeneratingTriangles finds all GrantPolytopes that generate the given vertex count V.
func FindGeneratingTriangles(V int, maxSearch int) []*GrantPolytope {
	var solutions []*GrantPolytope
	vf := float64(V)

	for i := 0; i < maxSearch; i++ {
		a := 0.1 + (vf/2-0.1)*float64(i)/float64(maxSearch-1)

		// Solve quadratic: 3b^2 + 4(a-V)b + V(V-2a) = 0
		A := 3.0
		B := 4 * (a - vf)
		C := vf * (vf - 2*a)

		disc := B*B - 4*A*C
		if disc < 0 {
			continue
		}
		b := (-B + math.Sqrt(disc)) / (2 * A)
		if b <= 0 {
			continue
		}
		c := vf - a - 2*b
		if !(c > b && b > a && a > 0) {
			continue
		}
		if math.Abs(a*a+b*b-c*c) >= 1e-6 {
			continue
		}

		// Deduplicate
		isNew := true
		for _, sol := range solutions {
			if math.Abs(sol.A-a) < 0.01 {
				isNew = false
				break
			}
		}
		if isNew {
			if p, err := NewGrantPolytope(a, b, c); err == nil {
				solutions = append(solutions, p)
			}
		}
	}
	return solutions
}

// GenerateFamilyTable prints the consecutive-leg Pythagorean family for n=1..15.
func GenerateFamilyTable() {
	fmt.Println()
	fmt.Println("================================================================================")
	fmt.Println("CONSECUTIVE-LEG PYTHAGOREAN FAMILY")
	fmt.Println("================================================================================")
	fmt.Printf("\n%3s  %-20s %-15s %6s %6s %6s %10s %10s\n",
		"n", "(a,b,c)", "(f1,f2)", "V", "F", "E", "theta", "r")
	fmt.Println("---------------------------------------------------------------------------------")

	for n := 1; n <= 15; n++ {
		p := ConsecutiveLeg(n)
		s := NewHarmonicSolid(p)
		triangle := fmt.Sprintf("(%d,%d,%d)", int(p.A), int(p.B), int(p.C))
		factors := fmt.Sprintf("(%d,%d)", int(p.F1), int(p.F2))
		fmt.Printf("%3d  %-20s %-15s %6d %6d %6d %10.4f %10.6f\n",
			n, triangle, factors,
			int(s.V), int(s.F), int(s.E),
			p.ThetaDegrees(), p.SelfSimilarRatio())
	}
}

// AnalyzeAllUniform analyzes all uniform polyhedra for GrantPolytope matches.
func AnalyzeAllUniform() {
	fmt.Println("================================================================================")
	fmt.Println("ANALYSIS OF UNIFORM POLYHEDRA")
	fmt.Println("================================================================================")

	// Merge and sort by name for deterministic output
	type entry struct {
		name string
		data SolidData
	}
	all := make([]entry, 0, len(PlatonicSolids)+len(ArchimedeanSolids))
	for name, data := range PlatonicSolids {
		all = append(all, entry{name, data})
	}
	for name, data := range ArchimedeanSolids {
		all = append(all, entry{name, data})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].name < all[j].name })

	for _, e := range all {
		fmt.Printf("\n%s: V=%d\n", e.name, e.data.V)
		triangles := FindGeneratingTriangles(e.data.V, 1000)
		if len(triangles) == 0 {
			fmt.Println("  No generating triangles found")
			continue
		}
		fmt.Printf("  Found %d generating triangle(s):\n", len(triangles))
		limit := min(3, len(triangles))
		for _, t := range triangles[:limit] {
			s := NewHarmonicSolid(t)
			fmt.Printf("  (%.4f, %.4f, %.4f)\n", t.A, t.B, t.C)
			fmt.Printf("  Face type: %d-gon, F=%.1f\n", s.FaceType, s.F)
		}
	}
}
