package layout

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SidebarLayout puts a side column by main; side springs open.
func SidebarLayout(open *bool, side, main func()) ui.Element {
	c := ui.Current()
	if open == nil {
		panic("layout: SidebarLayout needs open")
	}
	t := c.Theme()
	root := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch))
	return root.Children(func() {
		col := ui.Column().Style(s.Overflow(s.ClipX), s.Background(s.Palette.Surface))
		w := float32(0)
		if *open {
			w = t.Rem(16)
		}
		// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		col.Style(s.Width(ui.AnimateTo(func() float32 { return w }, ui.Snappy).Get)).Children(func() {
			// TODO(mygo 1.0): .Width(t.Rem(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(t.Rem(16)), s.Grow(1), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(1))).Children(side)
		})
		ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() {
			glyph := "panel-left-open"
			if *open {
				glyph = "panel-left-close"
			}
			// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.Button("").Label("Toggle sidebar").Style(s.Margin(t.Space(2))).Children(func() {
				ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			})
			kit.Click(kit.Press(b), sound.Toggle, func() {
				*open = !*open
				root.SetChanged()
				kit.Log("SidebarLayout", "toggled", "open", *open)
			})
			ui.Column().Style(s.Grow(1)).Children(main)
		})
	})
}
