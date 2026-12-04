// Package tileproj turns places into Web Mercator map tiles.
package tileproj

import (
	"math"
	"strconv"
	"strings"
)

// OSM is OpenStreetMap's standard tile URL template.
const OSM = "https://tile.openstreetmap.org/{z}/{x}/{y}.png"

// XY gives the fractional tile at zoom z.
func XY(lat, lng float64, z int) (x, y float64) {
	n := float64(uint(1) << z)
	x = (lng + 180) / 360 * n
	rl := lat * math.Pi / 180
	y = (1 - math.Log(math.Tan(rl)+1/math.Cos(rl))/math.Pi) / 2 * n
	return x, y
}

// LatLng gives the top-left corner of a tile.
func LatLng(tx, ty, z int) (lat, lng float64) {
	n := float64(uint(1) << z)
	lng = float64(tx)/n*360 - 180
	t := math.Pi * (1 - 2*float64(ty)/n)
	lat = 180 / math.Pi * math.Atan(math.Sinh(t))
	return lat, lng
}

// Cell is one tile and its pixel spot.
type Cell struct {
	X, Y, Z   int
	Left, Top int
}

// Grid tiles a view centered on a place.
func Grid(lat, lng float64, z, size, width, height int) []Cell {
	cx, cy := XY(lat, lng, z)
	left := cx - float64(width)/float64(2*size)
	top := cy - float64(height)/float64(2*size)
	sx, sy := math.Floor(left), math.Floor(top)
	n, cells := 1<<z, make([]Cell, 0, (width/size+1)*(height/size+1))
	for j := 0; j <= height/size; j++ {
		for i := 0; i <= width/size; i++ {
			ty := int(sy) + j
			if ty < 0 || ty >= n {
				continue
			}
			tx := ((int(sx)+i)%n + n) % n
			cells = append(cells, Cell{
				X: tx, Y: ty, Z: z,
				Left: int(math.Round((float64(i) + sx - left) * float64(size))),
				Top:  int(math.Round((float64(j) + sy - top) * float64(size))),
			})
		}
	}
	return cells
}

// URL fills a {z}/{x}/{y} tile template.
func URL(template string, x, y, z int) string {
	r := strings.NewReplacer("{z}", strconv.Itoa(z), "{x}", strconv.Itoa(x), "{y}", strconv.Itoa(y))
	return r.Replace(template)
}
