package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageItem is a labeled picture tile.
type ImageItem struct {
	Label string
	Image ui.ImageSource
}

// ImageChoice is picture tiles; the chosen one rings.
func ImageChoice(label string, items []ImageItem, selected *int) ui.Element {
	c := ui.Current()
	labels := make([]string, len(items))
	for i, it := range items {
		if it.Image == nil {
			panic("choice: ImageChoice items need images")
		}
		labels[i] = it.Label
	}
	distinct("ImageChoice", labels)
	if label == "" || selected == nil || *selected < 0 || *selected >= len(items) {
		panic("choice: ImageChoice needs a label and a valid selection")
	}
	t := c.Theme()
	changed := false
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.RadioGroup(func() {
		for i, it := range items {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(it.Label)
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.RadioBase(selected, i).Label(it.Label).Style(s.Direction(s.Vertical), s.Gap(t.Space(1.5)), s.Align(s.Center))
			ring := s.Palette.Accent.Alpha(0)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if *selected == i {
				ring = s.Palette.Accent
			} else if b.Hovered() {
				ring = s.Palette.Border
			}
			kit.Press(b).Children(func() {
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Radius(t.Radius + t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				frame := ui.Box().Style(s.Padding(t.Space(0.5)), s.Radius(t.Radius+t.Space(1)))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				frame.Border(2, frame.AnimateColor("ring", ring, quick)).Children(func() {
					ui.Box().Size(t.Space(24), t.Space(16)).Style(s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).Children(func() {
						ui.Image(it.Image).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
					})
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(it.Label).Style(s.FontSize(t.Rem(0.85)))
			})
			changed = kit.Changed(b, sound.Select) || changed
		}
	}).Label(label).Style(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(t.Space(3)))
	if changed {
		root.SetChanged()
		kit.Log("ImageChoice", "selected", "index", *selected)
	}
	return root
}
