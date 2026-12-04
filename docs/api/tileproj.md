# tileproj

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `Grid(lat float64; lng float64; z int; size int; width int; height int) []Cell`

Grid tiles a view centered on a place.

### `LatLng(tx int; ty int; z int) float64`

LatLng gives the top-left corner of a tile.

### `URL(template string; x int; y int; z int) string`

URL fills a {z}/{x}/{y} tile template.

### `XY(lat float64; lng float64; z int) float64`

XY gives the fractional tile at zoom z.

## 类型

### `type Cell { X, Y, Z int; Left, Top int }`

## 常量

### `OSM `

