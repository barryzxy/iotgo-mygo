package mail

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MailLabel is one colored mail label.
type MailLabel struct {
	ID, Name string
	Color    s.Color
}

// MailLabels toggles colored labels; cue Toggle.
func MailLabels(labels []MailLabel, selected *map[string]bool) ui.Element {
	c := ui.Current()
	if len(labels) == 0 || selected == nil || *selected == nil {
		panic("mail: MailLabels needs labels and state")
	}
	ids := make([]string, len(labels))
	for i, label := range labels {
		if label.Name == "" {
			panic(fmt.Sprintf("mail: MailLabels label %q needs a name", label.ID))
		}
		ids[i] = label.ID
	}
	unique("MailLabels", ids)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	room := root.LayoutBounds().W
	kit.Settle(root, []float32{room}, func() []float32 { return []float32{root.LayoutBounds().W} })
	// Padding, dot, check and gaps around the name.
	text := max(0, room-t.Space(10)-14)
	root.Children(func() {
		for i, label := range labels {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(label.ID)
			on := (*selected)[label.ID]
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chip := kit.Press(ui.ButtonBase().Label(label.Name).Style(s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999), s.NoShrink(true)).Checked(on))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			chip.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(chip.Hovered())).Mix(label.Color.Alpha(0.14), unit(on))
			}, ui.Snappy).Get))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			chip.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(label.Color, unit(on)) }, ui.Snappy).Get))
			kit.Stagger(root, chip, i).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .Background(label.Color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.NoShrink(true), s.Radius(999), s.Background(label.Color))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(label.Name).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true), s.MaxWidth(text), s.SingleLine(true))
					c.Key(on)
					if on {
						// TODO(mygo 1.0): .TextColor(label.Color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
						kit.Arrive(glyph("check", 12).Style(s.TextColor(label.Color)), s.Transform{Scale: 0.4}, 0)
					}
				})
			})
			// TODO(mygo 1.0): this handler changes (*selected)[label.ID], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			chip.OnClick(func() {
				(*selected)[label.ID] = !on
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("MailLabels", "toggled", "index", i, "on", !on)
			})
		}
	})
	return root
}
