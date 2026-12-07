package game

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatPointsOptions word the panel; Raise and Lower take names.
type StatPointsOptions struct{ Title, Points, Raise, Lower string }

// StatPoints spends points, never below start values; cue Tick.
func StatPoints(stats *[]Stat, points *int, o StatPointsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Attributes")
	if stats == nil || points == nil || len(*stats) == 0 || *points < 0 {
		panic(fmt.Sprintf("game: StatPoints %q needs stats and points of at least 0", o.Title))
	}
	names := make([]string, len(*stats))
	top := 1
	for i, s := range *stats {
		if s.Value < 0 {
			panic(fmt.Sprintf("game: StatPoints %q value %d is negative", s.Name, s.Value))
		}
		names[i] = s.Name
		top = max(top, s.Value)
	}
	unique("StatPoints", names)
	def(&o.Points, "%d points")
	def(&o.Raise, "Raise %s")
	def(&o.Lower, "Lower %s")
	t := c.Theme()
	root := card().Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	base := ui.Local(root, "base", func() map[string]int {
		m := map[string]int{}
		for _, s := range *stats {
			m[s.Name] = s.Value
		}
		return m
	})
	root.Children(func() {
		kit.CardHead("swords", o.Title, func() {
			tone := style.Palette.TextMuted
			if *points > 0 {
				tone = style.Palette.Warning
			}
			kit.Chip(fmt.Sprintf(o.Points, *points), tone)
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Padding(t.Space(2), t.Space(3)))
		list.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, s := range *stats {
				floor, seen := (*base)[s.Name]
				if !seen {
					(*base)[s.Name] = s.Value
					floor = s.Value
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(s.Name)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center), style.Padding(t.Space(1), 0))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Width(t.Space(22)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(s.Name).Style(style.FontSize(t.Rem(0.82)), style.FontWeight(style.Bold), style.Width(t.Space(22)), style.NoShrink(true), style.SingleLine(true))
					ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
						// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						meter(float32(s.Value)/float32(top), t.Accent.Mix(t.Warning, unit(s.Value > floor))).Style(style.Height(t.Space(1.5)))
					})
					step := func(label, mark string, on bool) ui.Element {
						b := kit.Press(ui.ButtonBase().Label(label).Size(t.Space(7), t.Space(7)).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.NoShrink(true), style.BorderWidth(1), style.BorderColor(style.Palette.
							Border)).Disabled(!on))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
						return b.Children(func() { glyph(mark, 14) })
					}
					refund := s.Value > floor && *points < math.MaxInt
					down := step(fmt.Sprintf(o.Lower, s.Name), "minus", refund)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Width(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					n := kit.Numeric(fmt.Sprint(s.Value)).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.Width(t.Space(8)), style.NoShrink(true), style.TextAlign(style.Center)).
						ContentTransition(ui.ContentTransition{Numeric: true})
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					n.TextColor(n.AnimateColor("ink", t.Text.Mix(t.Warning, unit(s.Value > floor)), ui.Snappy))
					up := step(fmt.Sprintf(o.Raise, s.Name), "plus", *points > 0 && s.Value < math.MaxInt)
					delta := 0
					if down.Clicked() && refund {
						delta = -1
					}
					if up.Clicked() && *points > 0 && s.Value < math.MaxInt {
						delta = 1
					}
					if delta != 0 {
						(*stats)[i].Value += delta
						*points -= delta
						root.SetChanged()
						sound.Play(sound.Tick)
						kit.Log("StatPoints", "spent", "stat", i, "delta", delta, "left", *points)
					}
				})
			}
		})
	})
	return root
}
