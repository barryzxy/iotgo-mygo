package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// IconButtonOptions tune an IconButton.
type IconButtonOptions struct {
	// Flat drops the border and fades in on hover.
	Flat bool
	// Dense shrinks the square hit target for a crowded row.
	Dense bool
	// Size sets the square's edge in DIP.
	Size float32
	// Active keeps the accent tint while chosen.
	Active bool
}

// IconButton is a square icon button with a required label.
func IconButton(c *ui.Context, label, iconName string, o IconButtonOptions) ui.Element {
	if label == "" {
		panic("button: IconButton needs a label")
	}
	t := c.Theme()
	// Thirty-two DIP is the square a toolbar's one or two actions want; a row of
	// twenty at that width outgrows the window and the last buttons cannot be
	// reached at all, so Dense takes the same face at a smaller edge, its glyph
	// that fits it rather than turning the row into a strip of boxes.
	slot, glyph := t.Space(8), t.Space(4)
	if o.Dense {
		slot, glyph = t.Space(5), t.Space(3.5)
	}
	if o.Size > 0 {
		slot = o.Size
	}
	b := kit.Press(ui.ButtonBase(c).Label(label).Tooltip(label).Size(slot, slot).Center().Radius(t.Radius).Checked(o.Active))
	idle, hover, press, ink := t.Surface, t.SurfaceHover, t.SurfacePressed, t.Text
	if o.Flat {
		idle, ink = t.Surface.Alpha(0), t.TextMuted
	}
	if o.Active {
		idle, ink = t.Accent.Alpha(0.12), t.Accent
	}
	b.Background(b.AnimateColor("bg", fill(b, idle, hover, press), ui.Snappy)).TextColor(ink)
	if !o.Flat {
		b.Border(1, t.Border)
	}
	b.Children(func() { ui.Icon(c, icon.Must(iconName)).Size(glyph, glyph) })
	kit.Clicked(b, sound.Tap)
	return b
}
