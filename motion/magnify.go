package motion

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MagnifyItem is one icon of a Magnify row.
type MagnifyItem struct {
	Icon, Label string
}

// MagnifyOptions tune the swell and its affordances.
type MagnifyOptions struct {
	Peak      float32
	Window    float32
	Indicator bool
}

// Magnify scales icons by pointer distance; a click picks one.
func Magnify(items []MagnifyItem, picked *int, o MagnifyOptions) ui.Element {
	c := ui.Current()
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
	t := ui.Untrack(c.Theme)
	size, gap, pad := t.Space(10), t.Space(2), t.Space(2)
	n := float32(len(items))
	width := 2 + 2*pad + n*size + (n-1)*gap
	pos := ui.NewSignal(float32(0))
	over := ui.NewSignal(false)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(gap), s.Align(s.End), s.Padding(pad), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	root.OnPointerMove(func(x, _ float32) {
		pos.Set(x)
		over.Set(true)
	})
	root.OnHover(func(in bool) { over.Set(in) })
	rtl := ui.Untrack(c.Direction) == ui.RightToLeft
	scaleAt := func(i int) float32 {
		center := 1 + pad + float32(i)*(size+gap) + size/2
		if rtl {
			center = width - center
		}
		target := float32(1)
		if d := abs(pos.Get() - center); over.Get() && d < o.Window*size {
			x := float64(d) / float64(o.Window*size/2)
			target += float32(math.Exp(-x*x/2)) * o.Peak
		}
		return target
	}
	return root.Children(func() {
		for i, it := range items {
			idx := i
			item := it
			b := ui.ButtonBase().Label(item.Label).Key(idx).Style(
				s.Width(size), s.Height(size), s.Radius(t.Radius), s.Align(s.Center), s.Justify(s.Center), s.Origin(0.5, 1),
				s.ScaleX(func() float32 { _ = pos.Get(); _ = over.Get(); return scaleAt(idx) }),
				s.ScaleY(func() float32 { _ = pos.Get(); _ = over.Get(); return scaleAt(idx) }),
			).Tooltip(item.Label)
			b.Children(func() {
				ui.Icon(icon.Must(item.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			})
			kit.Click(b, sound.Tap, func() {
				*picked = idx
				root.SetChanged()
				kit.Log("Magnify", "picked", "index", idx)
			})
			if o.Indicator && idx == *picked {
				ui.Box().Style(s.Width(4), s.Height(4), s.Radius(999), s.Background(s.Palette.Accent), s.AlignSelf(s.Center))
			}
		}
	})
}
