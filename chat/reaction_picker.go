package chat

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReactionPicker is a row of emoji; it scales in.
func ReactionPicker(label string, emoji []string, chosen *string) ui.Element {
	c := ui.Current()
	if label == "" || len(emoji) == 0 || chosen == nil {
		panic(fmt.Sprintf("chat: ReactionPicker %q needs a label, emoji and a choice", label))
	}
	for _, e := range emoji {
		if e == "" {
			panic(fmt.Sprintf("chat: ReactionPicker %q emoji must not be empty", label))
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(0.5)), s.Padding(t.Space(1)), s.Radius(999), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.12)})).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.8}, 0)
	return root.Children(func() {
		for i, e := range emoji {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			b := kit.Press(ui.ButtonBase().Label(e).Size(t.Space(8), t.Space(8)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).Checked(e == *chosen))
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			bg := s.Palette.SurfaceHover.Alpha(unit(b.Hovered()))
			if e == *chosen {
				bg = s.Palette.Accent.Alpha(0.15)
			}
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Background(b.AnimateColor("bg", bg, ui.Snappy)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				face := ui.Text(e).Style(s.FontSize(t.Rem(1.2)))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				k := 1 + 0.25*face.AnimateTo("grow", unit(b.Hovered()), ui.Bouncy)
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				face.Scale(k, k)
			})
			// TODO(mygo 1.0): this handler changes *chosen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				*chosen = e
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("ReactionPicker", "picked", "index", i)
			})
		}
	})
}
