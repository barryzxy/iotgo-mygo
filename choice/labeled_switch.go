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
	t := ui.Untrack(c.Theme)
	state := ptrBool(on)
	root := ui.SwitchBase(state).Label(label).Style(s.Gap(t.Space(2)))
	shown := state.Get
	root.Children(func() {
		w, h, in := t.Space(15), t.Space(6.5), t.Space(0.75)
		tr := ui.Box().Style(s.Width(w), s.Height(h)).Style(s.Radius(h/2), s.NoShrink(true), s.Overflow(s.Clip))
		off := t.Border.Mix(t.Text, 0.15)
		tr.Style(s.Background(ui.AnimateColorTo(func() s.Color { return off.Mix(t.Accent, unit(shown())) }, ui.Snappy).Get)).Children(func() {
			ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(t.Space(2)), s.Right(t.Space(2)), s.Dynamic(func() s.Attr {
				if shown() {
					return s.Of(s.Justify(s.Start))
				}
				return s.Of(s.Justify(s.End))
			})).Children(func() {
				ui.Text(func() string {
					if shown() {
						return o.On
					}
					return o.Off
				}).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText)).ContentTransition(ui.ContentTransition{})
			})
			knob := ui.Box().Style(s.Position(s.Absolute), s.Top(in), s.Left(in), s.Radius(h), s.Background(s.Palette.AccentText), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.25)})).Style(s.Width(h-2*in), s.Height(h-2*in))

			dx := ui.AnimateTo(func() float32 { return (w - h) * unit(shown()) }, ui.Snappy)
			knob.Style(s.X(dx.Get))
		})
		ui.Text(label)
	})
	kit.Change(root, sound.Toggle, func() {
		kit.Log("LabeledSwitch", "toggled", "on", *on)
	})
	return root
}
