package project

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Labels toggles colored label picker; cue Toggle.
func Labels(labels []string, selected *[]bool) ui.Element {
	c := ui.Current()
	if len(labels) == 0 || selected == nil || len(*selected) != len(labels) {
		panic("project: Labels needs labels and selection")
	}
	unique("Labels", labels)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, label := range labels {
			ink, on := labelInk(t, label), (*selected)[i]
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(label)
			b := pill(label, on, ink, func() {
				// TODO(mygo 1.0): .Background(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Size(t.Space(2), t.Space(2)).Style(s.NoShrink(true), s.Radius(999), s.Background(ink))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(label).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
				if on {
					c.Key("check")
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(glyph("check", 12), s.Transform{Scale: 0.4}, 0)
				}
			})
			kit.Stagger(root, b, i)
			// TODO(mygo 1.0): this handler changes (*selected)[i], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				(*selected)[i] = !on
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("Labels", "toggled", "index", i, "selected", !on)
			})
		}
	})
	return root
}
