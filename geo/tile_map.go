package geo

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/tileproj"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
)

// TileMapOptions size and feed a live tiled map.
type TileMapOptions struct {
	Label string
	// Width and Height are the map viewport in pixels.
	Width, Height float32
	// Zoom is the tile level, 1 to 19.
	Zoom int
	// TileURL is a {z}/{x}/{y} template; OpenStreetMap by default.
	TileURL string
	// TileSize is one tile's edge; 256 by default.
	TileSize int
}

// TileMap draws live map tiles with pins over them.
func TileMap(c *ui.Context, view *View, pins []MapPin, o TileMapOptions) ui.Element {
	def(&o.Label, "Map")
	if o.Width == 0 {
		o.Width = 320
	}
	if o.Height == 0 {
		o.Height = 200
	}
	if o.Zoom == 0 {
		o.Zoom = 12
	}
	if o.TileSize == 0 {
		o.TileSize = 256
	}
	def(&o.TileURL, tileproj.OSM)
	if view == nil || o.Zoom < 1 || o.Zoom > 19 {
		panic(fmt.Sprintf("geo: TileMap %q needs a view and zoom 1 to 19", o.Label))
	}
	valid("TileMap", o.Label, view.Center)
	names := make([]string, len(pins))
	for i, m := range pins {
		valid("TileMap", m.Name, m.At)
		names[i] = m.Name
	}
	unique("TileMap", names)
	t := c.Theme()
	root := ui.Box(c).Size(o.Width, o.Height).Radius(t.Radius).Clip().Border(1, t.Border).
		Role(ui.RoleGroup).Label(o.Label)
	cx, cy := tileproj.XY(view.Center.Lat, view.Center.Lng, o.Zoom)
	cells := tileproj.Grid(view.Center.Lat, view.Center.Lng, o.Zoom, o.TileSize, int(o.Width), int(o.Height))
	return root.Children(func() {
		for _, cell := range cells {
			url := tileproj.URL(o.TileURL, cell.X, cell.Y, cell.Z)
			netimage.Image(c, url, netimage.Options{Fit: ui.FillBox, MaxSide: o.TileSize, NoFade: true}).
				Absolute().Left(float32(cell.Left)).Top(float32(cell.Top)).Size(float32(o.TileSize), float32(o.TileSize))
		}
		for _, m := range pins {
			mx, my := tileproj.XY(m.At.Lat, m.At.Lng, o.Zoom)
			px := o.Width/2 + float32(mx-cx)*float32(o.TileSize) - 5
			py := o.Height/2 + float32(my-cy)*float32(o.TileSize) - 5
			ui.Box(c).Absolute().Left(px).Top(py).Size(10, 10).Radius(999).
				Background(t.Danger).Border(2, t.Background).Label(m.Name)
		}
	})
}
