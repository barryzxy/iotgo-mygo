package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Morph springs between a dot and a card on click.
func Morph(label string, open *bool, content func()) ui.Element {
	c := ui.Current()
	if label == "" || open == nil || content == nil {
		panic("motion: Morph needs a label, an open pointer and content")
	}
	t := c.Theme()
	root := ui.ButtonBase().Label(label)
	kit.Click(root, sound.Swipe, func() {
		*open = !*open
		root.SetChanged()
		kit.Log("Morph", "toggled", "open", *open)
	})
	w, h, r := t.Space(12), t.Space(12), t.Space(6)
	if *open {
		w, h, r = t.Space(60), t.Space(30), t.Radius
	}
	a := ui.Bouncy
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Clip is an attribute now: put s.Clip(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	root.Style(s.Width(ui.AnimateTo(func() float32 { return w }, a).Get)).Style(s.Height(ui.AnimateTo(func() float32 { return h }, a).Get)).Style(s.Radius(root.AnimateTo("r", r, a))).Style(s.Overflow(s.Clip)).Style(s.Background(s.Palette.Accent)).Style(s.TextColor(s.Palette.AccentText))
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	fade := ui.ElementTransition{Enter: &ui.Motion{}, Exit: &ui.Motion{}}
	return kit.Press(root.Checked(*open)).Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *open {
			// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			ui.Column().Style(s.Padding(t.Space(4))).Transition(fade).Children(content)
		}
	})
}
