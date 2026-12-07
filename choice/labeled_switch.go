package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LabeledSwitchOptions tune a LabeledSwitch.
type LabeledSwitchOptions struct {
	// On and Off show inside the track; "On", "Off".
	On, Off string
}

// LabeledSwitch is a switch whose inner text cross-fades.
func LabeledSwitch(label string, on *bool, o LabeledSwitchOptions) ui.Element {
	c := ui.Current()
	if label == "" || on == nil {
		panic("choice: LabeledSwitch needs a label and state")
	}
	if o.On == "" {
		o.On = "On"
	}
	if o.Off == "" {
		o.Off = "Off"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.SwitchBase(on).Label(label).Style(s.Gap(t.Space(2)))
	shown := *on
	root.Children(func() {
		w, h, in := t.Space(15), t.Space(6.5), t.Space(0.75)
		// TODO(mygo 1.0): .Radius(h / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		tr := ui.Box().Style(s.Width(w), s.Height(h)).Style(s.Radius(h/2), s.NoShrink(true), s.Overflow(s.Clip))
		off := t.Border.Mix(t.Text, 0.15)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		tr.Style(s.Background(ui.AnimateColorTo(func() s.Color { return off.Mix(t.Accent, unit(shown)) }, ui.Snappy).Get)).Children(func() {
			text, align := o.Off, s.End
			if shown {
				text, align = o.On, s.Start
			}
			// TODO(mygo 1.0): .Left(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Right(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(t.Space(2)), s.Right(t.Space(2)), s.Justify(align)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(text).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText)).ContentTransition(ui.ContentTransition{})
			})
			// TODO(mygo 1.0): .Top(in) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Left(in) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			knob := ui.Box().Style(s.Position(s.Absolute), s.Top(in), s.Left(in), s.Radius(h), s.Background(s.Palette.AccentText), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.25)})).Style(s.Width(h-2*in), s.Height(h-2*in))

			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			knob.Style(s.Translate(knob.AnimateTo("x", (w-h)*unit(shown), ui.Snappy), 0))
		})
		ui.Text(label)
	})
	kit.Change(root, sound.Toggle, func() {
		kit.Log("LabeledSwitch", "toggled", "on", *on)
	})
	return root
}
