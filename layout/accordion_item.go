package layout

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AccordionItem is a section of an Accordion: a header that folds
// content built by fn.
func AccordionItem(title string, open *bool, fn func()) ui.Element {
	c := ui.Current()
	if title == "" || open == nil {
		panic("layout: AccordionItem needs a title and open")
	}
	t := ui.Untrack(c.Theme)
	show := ui.NewSignal(*open)
	ui.Watch(show.Get, func(v, _ bool) { *open = v })
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		head := ui.ButtonBase().Style(s.Width(s.Fill), s.Justify(s.Start), s.Gap(t.Space(2)), s.Padding(theme.InsetRow.Pad()),
			s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover))).Expanded(show)
		head.Children(func() {
			chevron := ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			chevron.Style(s.Rotate(ui.AnimateTo(func() float32 { return -90 * unit(!show.Get()) }, ui.Snappy).Get))
			ui.Text(title).Style(s.FontWeight(s.Bold))
		})
		kit.Click(head, sound.Toggle, func() {
			show.Set(!show.Get())
			root.SetChanged()
			kit.Log("AccordionItem", "toggled", "open", show.Get())
		})
		Collapse(show.Get, func() {
			ui.Column().Style(s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(2))).Children(fn)
		})
		ui.Divider()
	})
}
