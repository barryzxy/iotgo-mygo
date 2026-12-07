package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LikertOptions tune a Likert.
type LikertOptions struct {
	// Labels run disagree to agree; five English steps.
	Labels []string
}

// Likert is a disagree to agree scale; -1 is unanswered.
func Likert(statement string, value *int, o LikertOptions) ui.Element {
	c := ui.Current()
	if len(o.Labels) == 0 {
		o.Labels = []string{"Strongly disagree", "Disagree", "Neutral", "Agree", "Strongly agree"}
	}
	distinct("Likert", o.Labels)
	if statement == "" || value == nil || *value < -1 || *value >= len(o.Labels) {
		panic("choice: Likert needs a statement and a value from -1 to len(Labels)-1")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		ui.Text(statement).Style(s.FontWeight(s.Bold))
		changed := false
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.RadioGroup(func() {
			for i, name := range o.Labels {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := ui.RadioBase(value, i).Label(name).Style(s.Grow(1), s.Basis(0), s.Direction(s.Vertical), s.Gap(t.Space(1.5)), s.Padding(t.Space(2), t.Space(1)), s.Radius(t.Radius), s.Align(s.Center))
				on := *value == i
				bg := s.Color{}
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if on {
					bg = s.Palette.Accent.Alpha(0.08)
				} else if b.Hovered() {
					bg = s.Palette.SurfaceHover
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				b.Background(b.AnimateColor("bg", bg, quick)).Children(func() {
					dot(b, on)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(name).Style(s.FontSize(t.Rem(0.85)), s.TextAlign(s.Center))
				})
				changed = kit.Changed(b, sound.Select) || changed
			}
		}).Label(statement).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Start))
		if changed {
			root.SetChanged()
			kit.Log("Likert", "answered", "value", *value)
		}
	})
}
