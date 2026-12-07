package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Step is a step's title and description.
type Step struct{ Title, Detail string }

// StepperNav is vertical steps with descriptions; lines fill.
func StepperNav(label string, steps []Step, current *int) ui.Element {
	c := ui.Current()
	if label == "" || len(steps) < 2 || current == nil || !valid(*current, len(steps)) {
		panic(fmt.Sprintf("navigation: StepperNav %q needs two steps and a current one", label))
	}
	for _, s := range steps {
		if s.Title == "" {
			panic(fmt.Sprintf("navigation: StepperNav %q steps need titles", label))
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(t.Space(80))).FocusGroup(ui.Vertical).Label(label)
	shown := *current
	return root.Children(func() {
		for i, s := range steps {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			done, on := i < shown, i == shown
			b := kit.Press(ui.ButtonBase().Label(s.Title).Style(style.Width(style.Fill), style.Radius(t.Radius)).Checked(on))
			b.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Stretch)).Children(func() {
					ui.Column().Style(style.Align(style.Center)).Children(func() {
						bg, edge, fg := style.Palette.Background, style.Palette.Border, style.Palette.TextMuted
						switch {
						case done:
							bg, edge, fg = style.Palette.Accent, style.Palette.Accent, style.Palette.AccentText
						case on:
							edge, fg = style.Palette.Accent, style.Palette.Accent
						}
						// TODO(mygo 1.0): .Border(b.AnimateColor("edge", edge, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						dot := ui.Box().Style(style.Width(t.Space(7)), style.Height(t.Space(7))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.BorderWidth(2), style.BorderColor(ui.AnimateColorTo(func() style.Color { return edge }, ui.Snappy).Get))
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						dot.Style(style.Background(ui.AnimateColorTo(func() style.Color { return bg }, ui.Snappy).Get)).Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return fg }, ui.Snappy).Get)).Children(func() {
							// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
							if done {
								ui.Icon(icon.Must("check")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
							} else {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Numeric(strconv.Itoa(i+1)).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.8))).ContentTransition(ui.ContentTransition{})
							}
						})
						if i < len(steps)-1 {
							// TODO(mygo 1.0): .MinHeight(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							line := ui.Column().Style(style.Grow(1), style.Width(2), style.MinHeight(t.Space(4)), style.Margin(t.Space(1), 0), style.Radius(999), style.Background(style.Palette.Border), style.Overflow(style.Clip))
							// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
							k := line.AnimateTo("fill", unit(done), ui.Smooth)
							line.Children(func() {
								// TODO(mygo 1.0): .Grow(k) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Box().Style(style.Grow(k), style.Width(style.Fill), style.Background(style.Palette.Accent))
								// TODO(mygo 1.0): .Grow(1 - k) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Box().Style(style.Grow(1 - k))
							})
						}
					})
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Grow(1), style.Gap(t.Space(0.5)), style.Padding(t.Space(1), 0, t.Space(4), 0)).Children(func() {
						title := ui.Text(s.Title).Style(style.FontWeight(style.Bold), style.SingleLine(true))
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						title.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.TextMuted.Mix(t.Text, unit(done || on)) }, ui.Snappy).Get))
						if s.Detail != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(s.Detail).Style(style.FontSize(t.Rem(0.85)))
						}
					})
				})
			})
			kit.Click(b, sound.Select, func() {
				if i != *current {
					*current = i
					root.SetChanged()
					kit.Log("StepperNav", "picked", "index", i)
				}
			})
		}
	})
}
