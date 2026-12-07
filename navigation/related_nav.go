package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RelatedNav is a titled list of links after content.
func RelatedNav(title string, links []string, picked *int) ui.Element {
	c := ui.Current()
	if title == "" || len(links) == 0 || picked == nil || *picked < -1 || *picked >= len(links) {
		panic(fmt.Sprintf("navigation: RelatedNav %q needs links and a pick or -1", title))
	}
	t := c.Theme()
	nudge := t.Space(1)
	if c.Direction() == ui.RightToLeft {
		nudge = -nudge
	}
	// TODO(mygo 1.0): .Width(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(t.Space(80)), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Label(title)
	return root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)), s.Padding(t.Space(1), t.Space(3)))
		for i, l := range links {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			b := rowBase(l)
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			k := b.AnimateTo("nudge", unit(b.Hovered()), ui.Snappy)
			b.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					ui.Text(l).Style(s.Grow(1), s.SingleLine(true), s.TextColor(s.Palette.Accent))
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					ui.Icon(icon.Must("arrow-right")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.Accent)).Translate(k*nudge, 0)
				})
			})
			if kit.Clicked(b, sound.Tap) {
				*picked = i
				root.SetChanged()
				kit.Log("RelatedNav", "picked", "index", i)
			}
		}
	})
}
