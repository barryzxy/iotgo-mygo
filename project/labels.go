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
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, label := range labels {
			ink, on := labelInk(t, label), (*selected)[i]

			b := pill(label, on, ink, func() {
				ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.NoShrink(true), s.Radius(999), s.Background(ink))
				ui.Text(label).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
				if on {
					kit.Arrive(glyph("check", 12), s.Transform{Scale: 0.4}, 0).Key("check")
				}
			})
			kit.Stagger(root, b, i).Key(label)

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
