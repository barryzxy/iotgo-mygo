package choice

import (
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FilterChips is chips choosing several, with a rolling count.
func FilterChips(label string, options []string, selected *[]string) ui.Element {
	c := ui.Current()
	distinct(who("FilterChips", label), options)
	subset(who("FilterChips", label), options, selected)
	if label == "" {
		panic("choice: " + who("FilterChips", label) + " needs a label")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(2)))
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
			ui.Text(label).Style(s.FontWeight(s.Bold))
			kit.Numeric(strconv.Itoa(len(*selected))).Style(s.TextColor(s.Palette.TextMuted))
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2))).Label(label).FocusGroup(ui.Horizontal).Children(func() {
			for _, option := range options {
				on := slices.Contains(*selected, option)
				chip := ui.ToggleBase(&on).Label(option).Style(s.Gap(t.Space(1)), s.Padding(theme.InsetChip.Pad()), s.Radius(999)).Key(option)
				bg, fg, edge := s.Palette.Background, s.Palette.Text, s.Palette.Border
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if on {
					bg, fg, edge = s.Palette.Accent.Alpha(0.14), s.Palette.Accent, s.Palette.Accent.Alpha(0.4)
				} else if chip.Hovered() {
					bg = s.Palette.SurfaceHover
				}
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				chip.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, quick).Get)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return edge }, quick).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, quick).Get))
				shown := on
				kit.Press(chip).Children(func() {
					check := ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					w := check.AnimateTo("w", 16*unit(shown), ui.Snappy)
					// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
					check.Style(s.Width(max(w, 0))).Style(ui.LiveOpacity(min(max(w/16, 0), 1)))
					ui.Text(option).Style(s.SingleLine(true))
				})
				kit.Change(chip, sound.Toggle, func() {
					*selected = flip(*selected, option)
					root.SetChanged()
					kit.Log("FilterChips", "toggled", "count", len(*selected))
				})
			}
		})
	})
}
