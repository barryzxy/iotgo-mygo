package motion

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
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
	t := c.Theme()
	size, gap, pad := t.Space(10), t.Space(2), t.Space(2)
	n := float32(len(items))
	width := 2 + 2*pad + n*size + (n-1)*gap
	// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(pad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(gap), style.Align(style.End), style.Padding(pad), style.Radius(t.Radius), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
	px, _, over := root.PointerPosition()
	rtl := c.Direction() == ui.RightToLeft
	return root.Children(func() {
		for i, it := range items {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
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
				// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
				b := ui.ButtonBase().Label(it.Label).Style(style.Width(size), style.Height(size)).Style(style.Radius(t.Radius), style.Align(style.Center), style.Justify(style.Center)).Style(style.Origin(0.5, 1)).Tooltip(it.Label)
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				k := b.AnimateTo("scale", s, ui.Snappy)
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				b.Style(style.ScaleX(k), style.ScaleY(k)).Children(func() {
					ui.Icon(icon.Must(it.Icon)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
				})
				kit.Click(b, sound.Tap, func() {
					*picked = i
					root.SetChanged()
					kit.Log("Magnify", "picked", "index", i)
				})
			}
			if !o.Indicator {
				add()
				continue
			}
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			slot := ui.Column().Style(style.Align(style.Center), style.Gap(t.Space(0.5)))
			slot.Children(func() {
				add()
				dot := float32(0)
				if i == *picked {
					dot = 1
				}
				ui.Box().Style(style.Width(t.Space(0.5)), style.Height(t.Space(0.5))).Style(style.Radius(999), style.Background(style.Palette.TextMuted), style.Opacity(dot))
			})
		}
	})
}
