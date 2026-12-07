package display

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepList shows done, current and next steps read-only.
func StepList(steps []string, current int) ui.Element {
	c := ui.Current()
	if len(steps) == 0 || current < 0 || current >= len(steps) {
		panic("display: StepList needs steps and a valid current index")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
		for i, step := range steps {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Key(i).Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				mark := ui.Column().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				bg := s.Palette.Background
				if i == current {
					bg = s.Palette.Accent
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				mark.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get))
				mark.Children(func() {
					if i < current {
						ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Success)).ContentTransition(ui.ContentTransition{})
					} else if i == current {
						ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999), s.Background(s.Palette.Accent)).ContentTransition(ui.ContentTransition{})
					}
				})
				ui.Text(step)
			})
		}
	})
}
