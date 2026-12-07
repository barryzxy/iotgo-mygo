package project

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EstimateOptions word the picker; Unit takes the points.
type EstimateOptions struct {
	Points      []int
	Label, Unit string
}

// Estimate selects story point chips; cue Select.
func Estimate(points *int, o EstimateOptions) ui.Element {
	c := ui.Current()
	if points == nil || *points < 0 {
		panic("project: Estimate needs nonnegative points")
	}
	if len(o.Points) == 0 {
		o.Points = []int{1, 2, 3, 5, 8, 13}
	}
	for i, value := range o.Points {
		if value <= 0 || slices.Contains(o.Points[:i], value) {
			panic(fmt.Sprintf("project: Estimate option %d is not positive or repeats", value))
		}
	}
	def(&o.Label, "Story points")
	def(&o.Unit, "%d pts")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			glyph("gauge", 14).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
			if *points > 0 {
				kit.Arrive(kit.Chip(fmt.Sprintf(o.Unit, *points), s.Palette.Accent), s.Transform{Scale: 0.8}, 0).Key("value")
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1.5)))
		row.Children(func() {
			for i, value := range o.Points {
				on := *points == value
				text := fmt.Sprint(value)
				b := kit.Press(ui.ButtonBase().Label(text).Style(s.Width(t.Space(9)), s.Height(t.Space(9))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Checked(on)).Key(value)
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.AccentText, unit(on)) }, ui.Snappy).Get))
				kit.Stagger(row, b, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(text).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				b.OnClick(func() {
					if !on {
						*points = value
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Estimate", "selected", "points", value)
					}
				})
			}
		})
	})
	return root
}
