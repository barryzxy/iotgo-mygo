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
	// Dense shrinks the square hit target.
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
	slot := t.Space(10)
	if o.Dense {
		slot = t.Space(8)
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
	b.Children(func() { ui.Icon(c, icon.Must(iconName)).Size(16, 16) })
	kit.Clicked(b, sound.Tap)
	return b
}
