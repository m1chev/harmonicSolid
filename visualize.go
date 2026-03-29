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
	"os"
	"strings"
)

// fibonacciSphere distributes n points approximately uniformly on a unit sphere
// using the golden spiral (Fibonacci sphere) algorithm.
func fibonacciSphere(n int) [][3]float64 {
	if n < 1 {
		return nil
	}
	points := make([][3]float64, n)
	phi := math.Pi * (math.Sqrt(5) - 1) // golden angle in radians
	for i := 0; i < n; i++ {
		y := 1.0 - (float64(i)/float64(n-1))*2.0
		r := math.Sqrt(1.0 - y*y)
		theta := phi * float64(i)
		points[i] = [3]float64{math.Cos(theta) * r, y, math.Sin(theta) * r}
	}
	return points
}

// GenerateHTML writes a self-contained interactive 3D HTML visualization of the solid.
// Open the resulting file in any modern browser — no server required.
func GenerateHTML(solid *HarmonicSolid, filename string) error {
	p := solid.Polytope
	n := int(math.Round(solid.V))
	vertices := fibonacciSphere(n)

	// Build JS vertex array literal
	var sb strings.Builder
	sb.WriteString("[")
	for i, v := range vertices {
		if i > 0 {
			sb.WriteString(",")
		}
		fmt.Fprintf(&sb, "[%.8f,%.8f,%.8f]", v[0], v[1], v[2])
	}
	sb.WriteString("]")
	verticesJS := sb.String()

	curvature := solid.Curvature
	if curvature == "" {
		curvature = "N/A"
	}

	cfStr := fmt.Sprintf("%v", p.ContinuedFraction(6))

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Harmonic Solid (%.6g, %.6g, %.6g)</title>
<style>
  * { margin: 0; padding: 0; box-sizing: border-box; }
  body { background: #0a0a0f; overflow: hidden; font-family: 'Courier New', monospace; }
  canvas { display: block; }
  #info {
    position: absolute;
    top: 16px; left: 16px;
    background: rgba(10,10,20,0.88);
    border: 1px solid rgba(100,160,255,0.3);
    border-radius: 8px;
    padding: 14px 18px;
    color: #a0c4ff;
    font-size: 13px;
    line-height: 1.75;
    pointer-events: none;
    min-width: 230px;
  }
  #info h2 { color: #e0ecff; font-size: 14px; margin-bottom: 8px; letter-spacing: 1px; }
  .label { color: #6699cc; }
  .val   { color: #ddeeff; }
  #hint {
    position: absolute;
    bottom: 14px; right: 16px;
    color: rgba(100,140,200,0.45);
    font-size: 11px;
  }
</style>
</head>
<body>
<div id="info">
  <h2>HARMONIC SOLID</h2>
  <span class="label">triangle: </span><span class="val">(%.6g, %.6g, %.6g)</span><br>
  <span class="label">factors:  </span><span class="val">(%.6g, %.6g)</span><br>
  <span class="label">V:        </span><span class="val">%.6g</span><br>
  <span class="label">E:        </span><span class="val">%.6g</span><br>
  <span class="label">F:        </span><span class="val">%.6g</span><br>
  <span class="label">face_type:</span><span class="val"> %d</span><br>
  <span class="label">theta:    </span><span class="val">%.4f&deg;</span><br>
  <span class="label">ratio:    </span><span class="val">%.6f</span><br>
  <span class="label">CF:       </span><span class="val">%s</span><br>
  <span class="label">euler:    </span><span class="val">%.6g</span><br>
  <span class="label">curvature:</span><span class="val"> %s</span>
</div>
<div id="hint">drag to rotate &middot; scroll to zoom &middot; right-drag to pan</div>

<script type="importmap">
{
  "imports": {
    "three": "https://esm.sh/three@0.160.0",
    "three/addons/": "https://esm.sh/three@0.160.0/examples/jsm/"
  }
}
</script>
<script type="module">
import * as THREE from 'three';
import { ConvexGeometry } from 'three/addons/geometries/ConvexGeometry.js';
import { OrbitControls } from 'three/addons/controls/OrbitControls.js';

const rawVerts = %s;

// Renderer
const renderer = new THREE.WebGLRenderer({ antialias: true });
renderer.setPixelRatio(window.devicePixelRatio);
renderer.setSize(window.innerWidth, window.innerHeight);
document.body.appendChild(renderer.domElement);

// Scene & camera
const scene = new THREE.Scene();
scene.background = new THREE.Color(0x0a0a0f);
const camera = new THREE.PerspectiveCamera(45, window.innerWidth / window.innerHeight, 0.1, 100);
camera.position.set(0, 0, 3.5);

// Controls
const controls = new OrbitControls(camera, renderer.domElement);
controls.enableDamping = true;
controls.dampingFactor = 0.06;
controls.minDistance = 1.5;
controls.maxDistance = 12;

// Lights
scene.add(new THREE.AmbientLight(0x334466, 1.5));
const dir1 = new THREE.DirectionalLight(0x88aaff, 2.5);
dir1.position.set(3, 4, 3);
scene.add(dir1);
const dir2 = new THREE.DirectionalLight(0xffeedd, 1.2);
dir2.position.set(-3, -2, -2);
scene.add(dir2);

// Build convex hull from Fibonacci sphere vertices
const points = rawVerts.map(([x, y, z]) => new THREE.Vector3(x, y, z));
const geo = new ConvexGeometry(points);

// Semi-transparent solid faces
const faceMat = new THREE.MeshPhongMaterial({
  color: 0x3366cc,
  emissive: 0x112244,
  specular: 0x88aaff,
  shininess: 60,
  transparent: true,
  opacity: 0.72,
  side: THREE.DoubleSide,
});
const mesh = new THREE.Mesh(geo, faceMat);
scene.add(mesh);

// Wireframe overlay
const wireMat = new THREE.MeshBasicMaterial({
  color: 0x88ccff,
  wireframe: true,
  transparent: true,
  opacity: 0.35,
});
scene.add(new THREE.Mesh(geo, wireMat));

// Vertex dots
const dotGeo = new THREE.BufferGeometry().setFromPoints(points);
scene.add(new THREE.Points(dotGeo, new THREE.PointsMaterial({ color: 0xaaddff, size: 0.04 })));

// Slow auto-rotate until the user interacts
let autoRotate = true;
controls.addEventListener('start', () => { autoRotate = false; });

(function animate() {
  requestAnimationFrame(animate);
  if (autoRotate) mesh.rotation.y += 0.004;
  controls.update();
  renderer.render(scene, camera);
})();

window.addEventListener('resize', () => {
  camera.aspect = window.innerWidth / window.innerHeight;
  camera.updateProjectionMatrix();
  renderer.setSize(window.innerWidth, window.innerHeight);
});
</script>
</body>
</html>`,
		// <title>
		p.A, p.B, p.C,
		// info panel
		p.A, p.B, p.C,
		p.F1, p.F2,
		solid.V, solid.E, solid.F,
		solid.FaceType,
		p.ThetaDegrees(),
		p.SelfSimilarRatio(),
		cfStr,
		solid.EulerCheck(),
		curvature,
		// JS vertex data
		verticesJS,
	)

	return os.WriteFile(filename, []byte(html), 0644)
}
