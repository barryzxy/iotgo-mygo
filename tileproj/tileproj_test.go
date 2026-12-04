package tileproj

import (
	"math"
	"testing"
)

// The equator's origin lands on a tile corner.
func TestXYEquator(t *testing.T) {
	x, y := XY(0, 0, 1)
	if x != 1 || y != 1 {
		t.Errorf("XY(0,0,1) = %v,%v, want 1,1", x, y)
	}
	lat, lng := LatLng(1, 1, 1)
	if lat != 0 || lng != 0 {
		t.Errorf("LatLng(1,1,1) = %v,%v, want 0,0", lat, lng)
	}
}

// A place rounds back to the tile that holds it.
func TestRoundTrip(t *testing.T) {
	lat, lng, z := 48.86, 2.35, 12
	x, y := XY(lat, lng, z)
	blat, blng := LatLng(int(math.Floor(x)), int(math.Floor(y)), z)
	nx, _ := XY(blat, blng, z)
	if math.Floor(nx) != math.Floor(x) {
		t.Errorf("tile corner maps back to x=%v, want %v", math.Floor(nx), math.Floor(x))
	}
	if math.Abs(blng-lng) > 0.2 || math.Abs(blat-lat) > 0.2 {
		t.Errorf("corner %v,%v far from %v,%v", blat, blng, lat, lng)
	}
}

// URL fills the zoom and tile slots.
func TestURL(t *testing.T) {
	got := URL("t/{z}/{x}/{y}.png", 3, 4, 5)
	if got != "t/5/3/4.png" {
		t.Errorf("URL = %q", got)
	}
}

// Grid straddles the centered place with whole tiles.
func TestGridCenters(t *testing.T) {
	cells := Grid(0, 0, 1, 256, 256, 256)
	if len(cells) == 0 {
		t.Fatal("no tiles")
	}
	cover := false
	for _, c := range cells {
		if c.Left <= 0 && 0 < c.Left+256 && c.Top <= 0 && 0 < c.Top+256 {
			cover = true
		}
	}
	if !cover {
		t.Errorf("no tile covers the center: %+v", cells)
	}
}
