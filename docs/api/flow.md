# flow

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `Bezier(from Pt; to Pt) Pt, Pt`

Bezier returns control points for a horizontal cubic edge.

### `CubicAt(p0 Pt; c1 Pt; c2 Pt; p1 Pt; t float64) Pt`

CubicAt evaluates a cubic curve at t within [0,1].

### `Default() Camera`

Default returns a camera at natural scale.

### `InRect(p Pt; min Pt; max Pt) bool`

InRect reports whether p lies inside the box bounds.

### `Route(kind EdgeKind; from Pt; to Pt; steps int) []Pt`

Route returns the polyline for one edge of a kind.

### `SampleCubic(p0 Pt; c1 Pt; c2 Pt; p1 Pt; n int) []Pt`

SampleCubic flattens a cubic curve into n plus one points.

## 类型

### `type Camera { Pan Pt (Pan is the screen-space translation.); Zoom float64 (Zoom is the scale factor; one is natural size.) }`

### `type EdgeKind { int }`

### `type History { past []T; future []T; limit int }`

### `type Pt { X, Y float64 }`

## 常量

### `EdgeBezier `

### `EdgeStep `

### `EdgeStraight EdgeKind`

