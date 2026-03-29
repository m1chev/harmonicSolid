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
	"bufio"
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func runDemo() {
	GenerateFamilyTable()
	AnalyzeAllUniform()

	fmt.Println()
	fmt.Println("================================================================================")
	fmt.Println("SPECIFIC EXAMPLES")
	fmt.Println("================================================================================")

	alpha, _ := NewGrantPolytope(5, 12, 13)
	alphaSolid := NewHarmonicSolid(alpha)
	fmt.Println("\n(5, 12, 13) POLYHEDRON:")
	fmt.Println(alphaSolid.Summary())

	grantha, _ := NewGrantPolytope(6, math.Sqrt(85), 11)
	granthaSolid := NewHarmonicSolid(grantha)
	fmt.Println("\n(6, sqrt(85), 11) POLYHEDRON:")
	fmt.Println(granthaSolid.Summary())
}

func runFor(a, b float64, viz bool) {
	c := math.Sqrt(a*a + b*b)
	polytope, err := NewGrantPolytope(a, b, c)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	solid := NewHarmonicSolid(polytope)
	fmt.Printf("\n(%.6g, %.6g, %.6g) POLYHEDRON:\n", a, b, c)
	fmt.Println(solid.Summary())

	if viz {
		if err := os.MkdirAll("export", 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating export directory: %v\n", err)
			return
		}
		filename := fmt.Sprintf("export/polyhedron_%.6g_%.6g_%.6g.html", a, b, c)
		if err := GenerateHTML(solid, filename); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing HTML: %v\n", err)
		} else {
			fmt.Printf("  visualization: %s\n", filename)
		}
	}
}

func main() {
	demo := flag.Bool("demo", false, "Run full demonstration")
	aFlag := flag.Float64("a", 0, "First leg (a)")
	bFlag := flag.Float64("b", 0, "Second leg (b)")
	viz := flag.Bool("viz", false, "Generate interactive 3D HTML visualization")
	flag.Parse()

	switch {
	case *demo:
		runDemo()
	case *aFlag != 0 && *bFlag != 0:
		runFor(*aFlag, *bFlag, *viz)
	default:
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Enter first leg (a): ")
		lineA, _ := reader.ReadString('\n')
		fmt.Print("Enter second leg (b): ")
		lineB, _ := reader.ReadString('\n')

		a, err1 := strconv.ParseFloat(strings.TrimSpace(lineA), 64)
		b, err2 := strconv.ParseFloat(strings.TrimSpace(lineB), 64)
		if err1 != nil || err2 != nil {
			fmt.Fprintln(os.Stderr, "Invalid input: please enter numeric values.")
			os.Exit(1)
		}
		runFor(a, b, *viz)
	}
}
