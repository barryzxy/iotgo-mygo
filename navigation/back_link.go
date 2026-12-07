package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BackLink is an arrow and label; hover nudges it.
func BackLink(label string) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("navigation: BackLink needs a label")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius), s.TextColor(s.Palette.
		Accent)))
	back := float32(-1)
	if c.Direction() == ui.RightToLeft {
		back = 1
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	hot := b.Hovered() || b.Focused()
	b.Children(func() {
		arrow := ui.Icon(icon.Must("arrow-left")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		arrow.Style(s.Translate(back*t.Space(1)*arrow.AnimateTo("nudge", unit(hot), ui.Bouncy), 0))
		ui.Text(label)
	})
	kit.Clicked(b, sound.Tap)
	return b
}
