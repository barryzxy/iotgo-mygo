package devtools

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ErrorGroup is one grouped error; Trend is recent counts.
type ErrorGroup struct {
	ID, Type, Message, Last string
	Count, Users            int64
	Trend                   []float64
	Resolved                bool
}

// ErrorsOptions word the panel; Label takes type and message.
type ErrorsOptions struct{ Title, Label, Event, Events, User, Users, Resolved, Empty string }

// Errors lists grouped errors with counts; cue Select.
func Errors(groups []ErrorGroup, selected *string, o ErrorsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Errors")
	if selected == nil {
		panic(fmt.Sprintf("devtools: Errors %q needs a selection", o.Title))
	}
	ids := make([]string, len(groups))
	var total int64
	for i, g := range groups {
		if g.Type == "" || g.Count < 1 || g.Users < 0 {
			panic(fmt.Sprintf("devtools: Errors %q needs a type, a count of at least 1 and users of at least 0", g.ID))
		}
		if len(g.Trend) > 0 {
			if lo, _ := bounds("Errors "+g.ID, g.Trend); lo < 0 {
				panic(fmt.Sprintf("devtools: Errors %q trend has a negative count", g.ID))
			}
		}
		if g.Count > math.MaxInt64-total {
			panic(fmt.Sprintf("devtools: Errors %q total count overflows", o.Title))
		}
		total += g.Count
		ids[i] = g.ID
	}
	if len(groups) > 0 {
		unique("Errors", ids)
	}
	def(&o.Label, "%s: %s")
	def(&o.Event, "%s event")
	def(&o.Events, "%s events")
	def(&o.User, "%s user")
	def(&o.Users, "%s users")
	def(&o.Resolved, "Resolved")
	def(&o.Empty, "No errors")
	t := c.Theme()
	plural := func(n int64, one, many string) string {
		if n == 1 {
			return fmt.Sprintf(one, number(n))
		}
		return fmt.Sprintf(many, number(n))
	}
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("bug", o.Title, func() { kit.Chip(plural(total, o.Event, o.Events), s.Palette.Danger) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			if len(groups) == 0 {
				empty("shield-check", o.Empty)
			}
			for i, g := range groups {
				on := *selected == g.ID
				ink, mark := s.Palette.Danger, "bug"
				if g.Resolved {
					ink, mark = s.Palette.Success, "circle-check"
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(g.ID)
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Label, g.Type, g.Message)).Style(s.Width(s.Fill), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(on))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.08), unit(on)), ui.Snappy))
				kit.Stagger(list, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
						tile(mark, ink, t.Space(8))
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(g.Type).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.TextColor(ink), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							if g.Message != "" {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(g.Message).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							}
							// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(plural(g.Users, o.User, o.Users)).Style(s.FontSize(t.Rem(0.68)), s.NoShrink(true))
								if g.Last != "" {
									dot()
									// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									kit.Muted(g.Last).Style(s.FontSize(t.Rem(0.68)), s.MinWidth(0), s.SingleLine(true))
								}
							})
						})
						// TODO(mygo 1.0): .Width(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Width(t.Space(20)), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
							if g.Resolved {
								kit.Chip(o.Resolved, s.Palette.Success)
							} else {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .MaxWidth(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Numeric(number(g.Count)).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(20)), s.SingleLine(true))
							}
							if len(g.Trend) > 1 {
								trend(g.Trend, ink)
							}
						})
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*selected = g.ID
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Errors", "selected", "index", i)
				}
			}
		})
	})
	return root
}

// trend is a small line that draws in.
func trend(points []float64, ink s.Color) {
	c := ui.Current()
	t := c.Theme()
	lo, hi := bounds("trend", points)
	// TODO(mygo 1.0): .Height(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(5)))
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	draw := box.Keyframes("draw", []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		p.StrokePath(spark(r, points, lo, hi).Trim(0, draw), t.Space(0.375), ink)
	}))
}
