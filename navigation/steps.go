package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Steps are numbered steps joined by filling lines.
func Steps(label string, steps []string, current *int) ui.Element {
	c := ui.Current()
	if label == "" || len(steps) < 2 || current == nil || !valid(*current, len(steps)) {
		panic(fmt.Sprintf("navigation: Steps %q needs two steps and a current one", label))
	}
	t := c.Theme()
	root := ui.Row().Style(s.Width(s.Fill), s.Align(s.Start)).FocusGroup(ui.Horizontal).Label(label)
	shown := *current
	return root.Children(func() {
		for i, name := range steps {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			if i > 0 {
				// TODO(mygo 1.0): .Margin(t.Space(4) - 1) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				line := ui.Row().Style(s.Grow(1), s.Height(2), s.Margin(t.Space(4)-1, t.Space(1), 0, t.Space(1)), s.Radius(999), s.Background(s.Palette.Border))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				k := line.AnimateTo("fill", unit(i <= shown), ui.Smooth)
				// TODO(mygo 1.0): .Clip is an attribute now: put s.Clip(…) in the element's Style, given a signal or a function of the state
				line.Style(s.Overflow(s.Clip)).Children(func() {
					// TODO(mygo 1.0): .Grow(k) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Grow(k), s.Height(s.Fill), s.Background(s.Palette.Accent))
					// TODO(mygo 1.0): .Grow(1 - k) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Grow(1 - k))
				})
			}
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(name).Checked(i == shown)).Style(s.Gap(t.Space(1.5)))
			done, on := i < shown, i == shown
			bg, edge, fg := s.Palette.Background, s.Palette.Border, s.Palette.TextMuted
			switch {
			case done:
				bg, edge, fg = s.Palette.Accent, s.Palette.Accent, s.Palette.AccentText
			case on:
				edge, fg = s.Palette.Accent, s.Palette.Accent
			}
			b.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .Border(b.AnimateColor("edge", edge, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					dot := ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.BorderWidth(2), s.BorderColor(ui.AnimateColorTo(func() s.Color { return edge }, ui.Snappy).Get))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).Children(func() {
						// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
						if done {
							ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
						} else {
							kit.Numeric(strconv.Itoa(i + 1)).Style(s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{})
						}
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(b.AnimateColor("name", t.TextMuted.Mix(t.Text, unit(on)), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(name).Style(s.FontSize(t.Rem(0.85)), s.SingleLine(true), s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Text, unit(on)) }, ui.Snappy).Get))
				})
			})
			kit.Click(b, sound.Select, func() {
				if i != *current {
					*current = i
					root.SetChanged()
					kit.Log("Steps", "picked", "index", i)
				}
			})
		}
	})
}
