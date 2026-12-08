package geo

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/tileproj"
	s "github.com/egoist/mygo/style"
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

// // TileMap draws live map tiles with pins over them. view is a signal
// // so the tiles and pins move when the app centers the map elsewhere.
func TileMap(view *ui.Signal[View], pins []MapPin, o TileMapOptions) ui.Element {
	c := ui.Current()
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
	valid("TileMap", o.Label, view.Peek().Center)
	names := make([]string, len(pins))
	for i, m := range pins {
		valid("TileMap", m.Name, m.At)
		names[i] = m.Name
	}
	unique("TileMap", names)
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Width(o.Width), s.Height(o.Height)).Style(s.Radius(t.Radius), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Role(ui.RoleGroup).Label(o.Label)
	return root.Children(func() {
		// Tiles and pins are placed from the center, so a new center remakes them.
		ui.DynamicOn(view.Get, func(v View) {
			cx, cy := tileproj.XY(v.Center.Lat, v.Center.Lng, o.Zoom)
			for _, cell := range tileproj.Grid(v.Center.Lat, v.Center.Lng, o.Zoom, o.TileSize, int(o.Width), int(o.Height)) {
				url := tileproj.URL(o.TileURL, cell.X, cell.Y, cell.Z)
				netimage.Image(url, netimage.Options{Fit: ui.FillBox, MaxSide: o.TileSize, NoFade: true}).
					Style(s.Position(s.Absolute), s.Left(float32(cell.Left)), s.Top(float32(cell.Top)), s.Width(float32(o.TileSize)), s.Height(float32(o.TileSize)))
			}
			for _, m := range pins {
				mx, my := tileproj.XY(m.At.Lat, m.At.Lng, o.Zoom)
				px := o.Width/2 + float32(mx-cx)*float32(o.TileSize) - 5
				py := o.Height/2 + float32(my-cy)*float32(o.TileSize) - 5
				ui.Box().Style(s.Position(s.Absolute), s.Left(px), s.Top(py), s.Radius(999), s.Background(s.Palette.
					Danger), s.BorderWidth(2), s.BorderColor(s.Palette.
					Background)).Style(s.Width(10), s.Height(10)).
					Label(m.Name)
			}
		})
	})
}
