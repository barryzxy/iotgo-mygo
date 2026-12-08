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
	t := ui.Untrack(c.Theme)
	show := ui.NewSignal(*open)
	ui.Watch(show.Get, func(v, _ bool) { *open = v })
	root := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch))
	sideW := ui.AnimateTo(func() float32 {
		if show.Get() {
			return t.Rem(16)
		}
		return 0
	}, ui.Snappy)
	return root.Children(func() {
		col := ui.Column().Style(s.Overflow(s.ClipX), s.Background(s.Palette.Surface))
		col.Style(s.Width(func() float32 { return sideW.Get() })).Children(func() {
			ui.Column().Style(s.Width(t.Rem(16)), s.Grow(1), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(1))).Children(side)
		})
		ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() {
			b := ui.Button("").Label("Toggle sidebar").Style(s.Margin(t.Space(2))).Children(func() {
				ui.DynamicOn(show.Get, func(on bool) {
					name := "panel-left-open"
					if on {
						name = "panel-left-close"
					}
					ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				})
			})
			kit.Click(kit.Press(b), sound.Toggle, func() {
				show.Set(!show.Get())
				root.SetChanged()
				kit.Log("SidebarLayout", "toggled", "open", show.Get())
			})
			ui.Column().Style(s.Grow(1)).Children(main)
		})
	})
}
