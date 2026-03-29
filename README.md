# Harmonic Solids

> Originally conceived by **Robert Edward Grant** — [robertedwardgrant.com](https://robertedwardgrant.com/) — who retains full rights to the underlying theory and concept.

## What are Harmonic Solids?

Harmonic Solids are a class of polyhedra generated from **Pythagorean triples** — integer sets (a, b, c) satisfying a² + b² = c².

For each such triple the number of vertices of the corresponding solid is:

```
V = a + 2b + c
```

From V, the full topology is derived via Euler's formula (V − E + F = 2), yielding the edge count, face count, face type (triangles, quads, or pentagons), and **curvature**:

| Faces per vertex | Curvature |
|---|---|
| < 6 | Positive (spherical) |
| = 6 | Zero (flat / Euclidean) |
| > 6 | Negative (hyperbolic) |

The tool also matches computed solids against the five **Platonic** and thirteen **Archimedean** uniform polyhedra.

## Usage

```bash
# Build
go build -o harmonicSolids .

# Interactive mode (prompts for a and b)
./harmonicSolids

# Compute from a specific Pythagorean triple
./harmonicSolids -a 3 -b 4          # c is derived automatically (c = 5)
./harmonicSolids -a 5 -b 12 -viz    # also generates an interactive 3D HTML file

# Full demonstration (family table + uniform-solid analysis)
./harmonicSolids -demo
```

### Flags

| Flag | Description |
|---|---|
| `-a` | First leg of the Pythagorean triple |
| `-b` | Second leg of the Pythagorean triple |
| `-viz` | Export an interactive 3D HTML visualization |
| `-demo` | Run the full demonstration suite |

Visualization files are written to `export/polyhedron_<a>_<b>_<c>.html` and open in any modern browser.

## License

GNU Affero General Public License v3.0 — see [LICENSE](LICENSE).
