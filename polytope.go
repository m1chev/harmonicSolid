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
)

// GrantPolytope is a Pythagorean triple serving as generator for a Harmonic Solid.
type GrantPolytope struct {
	A, B, C float64 // Short leg (Differential Mean), Middle leg (Geometric Mean), Hypotenuse (Arithmetic Mean)
	F1, F2  float64 // c-a, c+a
}

// NewGrantPolytope creates a GrantPolytope from triangle sides, validating the Pythagorean condition.
func NewGrantPolytope(a, b, c float64) (*GrantPolytope, error) {
	if math.Abs(a*a+b*b-c*c) > 1e-10 {
		return nil, fmt.Errorf("not Pythagorean: %.6g^2 + %.6g^2 != %.6g^2", a, b, c)
	}
	return &GrantPolytope{A: a, B: b, C: c, F1: c - a, F2: c + a}, nil
}

// GrantPolytopeFromFactors creates a GrantPolytope from harmonic factors (f1 = c-a, f2 = c+a).
func GrantPolytopeFromFactors(f1, f2 float64) *GrantPolytope {
	a := (f2 - f1) / 2
	b := math.Sqrt(f1 * f2)
	c := (f1 + f2) / 2
	p, _ := NewGrantPolytope(a, b, c)
	return p
}

// ConsecutiveLeg generates the nth member of the consecutive-leg Pythagorean family.
func ConsecutiveLeg(n int) *GrantPolytope {
	a := float64(2*n + 1)
	b := float64(2 * n * (n + 1))
	c := b + 1
	p, _ := NewGrantPolytope(a, b, c)
	return p
}

func isClose(x float64) bool {
	return math.Abs(x-math.Round(x)) < 1e-9
}

// IsIntegerTriple returns true if all sides are integers.
func (p *GrantPolytope) IsIntegerTriple() bool {
	return isClose(p.A) && isClose(p.B) && isClose(p.C)
}

// IntegerCount counts how many of a, b, c are integers.
func (p *GrantPolytope) IntegerCount() int {
	count := 0
	for _, x := range []float64{p.A, p.B, p.C} {
		if isClose(x) {
			count++
		}
	}
	return count
}

// FaceType returns the polygon type of faces (3=tri, 4=quad, 5=pent).
func (p *GrantPolytope) FaceType() int {
	return 6 - p.IntegerCount()
}

// Theta returns the characteristic angle in radians.
func (p *GrantPolytope) Theta() float64 {
	return math.Acos(p.B / p.C)
}

// ThetaDegrees returns the characteristic angle in degrees.
func (p *GrantPolytope) ThetaDegrees() float64 {
	return p.Theta() * 180 / math.Pi
}

// SelfSimilarRatio returns the cascade ratio r = c/b.
func (p *GrantPolytope) SelfSimilarRatio() float64 {
	return p.C / p.B
}

// ContinuedFraction computes the continued fraction of c/b up to the given number of terms.
func (p *GrantPolytope) ContinuedFraction(terms int) []int {
	x := p.C / p.B
	cf := make([]int, 0, terms)
	for i := 0; i < terms; i++ {
		ai := int(x)
		cf = append(cf, ai)
		if math.Abs(x-float64(ai)) < 1e-10 {
			break
		}
		x = 1 / (x - float64(ai))
	}
	return cf
}
