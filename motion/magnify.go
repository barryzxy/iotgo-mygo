package motion

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// MagnifyItem is one icon of a Magnify row.
type MagnifyItem struct {
	Icon, Label string
}

// MagnifyOptions tune the swell and its affordances.
type MagnifyOptions struct {
	// Peak is the extra scale directly under the pointer; 0.6 when zero.
	Peak float32
	// Window is how far from the pointer an icon still swells, in icon sizes;
	// 2.5 when zero. Icons past the edge stay exactly base-sized.
	Window float32
	// Indicator marks the picked icon with a small dot beneath it.
	Indicator bool
}

// Magnify scales icons by pointer distance; a click picks one. The swell follows
// a Gaussian curve inside Window so neighbors glide rather than step, and drops
// to zero past the edge so far icons never grow. Each icon carries a hover
// tooltip, and Indicator can dot the current pick.
func Magnify(c *ui.Context, items []MagnifyItem, picked *int, o MagnifyOptions) ui.Element {
	if len(items) == 0 || picked == nil {
		panic("motion: Magnify needs items and a picked pointer")
	}
	if o.Peak <= 0 {
		o.Peak = 0.6
	}
	if o.Window <= 0 {
		o.Window = 2.5
	}
	for _, it := range items {
		if it.Label == "" {
			panic("motion: Magnify items need labels")
		}
		icon.Must(it.Icon)
	}
	t := c.Theme()
	size, gap, pad := t.Space(10), t.Space(2), t.Space(2)
	n := float32(len(items))
	width := 2 + 2*pad + n*size + (n-1)*gap
	root := ui.Row(c).AlignSelf(ui.Start).Gap(gap).AlignItems(ui.End).Padding(pad).Radius(t.Radius).Background(t.Surface).Border(1, t.Border)
	px, _, over := root.PointerPosition()
	rtl := c.Direction() == ui.RightToLeft
	return root.Children(func() {
		for i, it := range items {
			c.Key(i)
			center := 1 + pad + float32(i)*(size+gap) + size/2
			if rtl {
				center = width - center
			}
			s := float32(1)
			// Gaussian bell confined to the window: smooth near, exactly base far.
			if d := abs(px - center); over && d < o.Window*size {
				x := float64(d) / float64(o.Window*size/2)
				s += float32(math.Exp(-x*x/2)) * o.Peak
			}
			// add builds the button under whatever element is currently open.
			add := func() {
				b := ui.ButtonBase(c).Label(it.Label).Size(size, size).Radius(t.Radius).Center().
					TransformOrigin(0.5, 1).Tooltip(it.Label)
				k := b.AnimateTo("scale", s, ui.Snappy)
				b.Scale(k, k).Children(func() { ui.Icon(c, icon.Must(it.Icon)).Size(theme.IconSizePx, theme.IconSizePx) })
				if kit.Clicked(b, sound.Tap) {
					*picked = i
					root.SetChanged()
					kit.Log("Magnify", "picked", "index", i)
				}
			}
			if !o.Indicator {
				add()
				continue
			}
			slot := ui.Column(c).AlignItems(ui.Center).Gap(t.Space(0.5))
			slot.Children(func() {
				add()
				dot := float32(0)
				if i == *picked {
					dot = 1
				}
				ui.Box(c).Size(t.Space(0.5), t.Space(0.5)).Radius(999).Background(t.TextMuted).Opacity(dot)
			})
		}
	})
}
