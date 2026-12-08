package game

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HealthBarOptions word the bar; Count takes hp and max.
type HealthBarOptions struct{ Label, Count string }

// HealthBar shows hit points; damage leaves a trail that drains.
func HealthBar(hp, most int, o HealthBarOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "HP")
	if most <= 0 || hp < 0 || hp > most {
		panic(fmt.Sprintf("game: HealthBar %q needs 0 <= hp <= max and a positive max", o.Label))
	}
	def(&o.Count, "%d / %d")
	t := c.Theme()
	share := float32(float64(hp) / float64(most))
	ink := style.Palette.Success
	switch {
	case share <= 0.25:
		ink = style.Palette.Danger
	case share <= 0.5:
		ink = style.Palette.Warning
	}
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5))).Role(ui.RoleMeter).Label(o.Label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	prev := ui.NewSignal[float32](share)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	held := ui.NewSignal(share)
	hit := ui.NewSignal(time.Time{})
	now := c.Now()
	if share < prev.Peek() {
		// The trail holds where the bar was, then drains.
		*held = max(*held, prev.Peek())
		if now.Sub(*hit) > 450*time.Millisecond {
			*held = prev.Peek()
		}
		*hit = now
	}
	prev.Set(share)
	trail := share
	if wait := 450*time.Millisecond - now.Sub(*hit); wait > 0 {
		trail = *held
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(wait)
	}
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			g := glyph("heart", 14)
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			g.TextColor(ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get)
			if share <= 0.25 && hp > 0 {
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
				s := 1 + 0.15*float32(g.Loop("beat", 900*time.Millisecond, ui.EaseInOut))
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				g.Scale(s, s)
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Label).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Count, hp, most)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
		// TODO(mygo 1.0): .Height(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(3.5)), style.Radius(999), style.Background(style.Palette.SurfaceHover))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		fill := bar.AnimateTo("fill", share, ui.Snappy)
		lag := bar.AnimateTo("trail", trail, ui.Smooth)
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		col := bar.AnimateColor("ink", ink, ui.Snappy)
		bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
			if lag > fill {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * lag, H: r.H}, style.Palette.Danger.Alpha(0.35), 999)
			}
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill, H: r.H}, col, 999)
			p.Fill(ui.Rect{X: r.X + r.H/2, Y: r.Y + r.H*0.18, W: max(0, r.W*fill-r.H), H: r.H * 0.22}, style.Palette.Background.Alpha(0.3), 999)
		}))
	})
	return root
}
