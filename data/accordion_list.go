package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AccordionListOptions tune an AccordionList.
type AccordionListOptions struct {
	// AllowCollapse lets a click close the open row. nil defaults to true;
	// set it to false to always keep exactly one row expanded.
	AllowCollapse *bool
}

// AccordionList opens one row's detail at a time.
func AccordionList(label string, titles []string, open *int, detail func(i int), o AccordionListOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(titles) == 0 || open == nil || detail == nil || *open < -1 || *open >= len(titles) {
		panic(fmt.Sprintf("data: AccordionList %q needs titles, an open row or -1, and a detail", label))
	}
	allowCollapse := o.AllowCollapse == nil || *o.AllowCollapse
	unique("AccordionList", label, titles)
	t := c.Theme()
	root := frame(label).Dividers(s.Rule{Width: 1, Color: s.Palette.Border})
	shown := *open
	return root.Children(func() {
		for i, title := range titles {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(title)
			on := i == shown
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(title).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)))).Expanded(on)
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get)).Children(func() {
					ui.Text(title).Style(s.FontWeight(s.Bold), s.Grow(1))
					chevron(on)
				})
				// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					next := i
					if on && allowCollapse {
						next = -1
					}
					if next != *open {
						*open = next
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("AccordionList", "toggled", "index", i, "open", next >= 0)
					}
				})
				kids(on, func() {
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(0, t.Space(3), t.Space(3), t.Space(3))).Children(func() { detail(i) })
				})
			})
		}
	})
}
