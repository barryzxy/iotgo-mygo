package agent

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContextMeterOptions tune a ContextMeter.
type ContextMeterOptions struct {
	Label, Tokens, Warning string
}

// ContextMeter is a ring of context used; warns near full.
func ContextMeter(used, limit int, o ContextMeterOptions) ui.Element {
	c := ui.Current()
	if used < 0 || limit <= 0 || used > limit {
		panic(fmt.Sprintf("agent: ContextMeter needs 0 ≤ used ≤ limit, got %d of %d", used, limit))
	}
	def(&o.Label, "Context window")
	def(&o.Tokens, "%s of %s tokens")
	def(&o.Warning, "Older messages will be summarized")
	t := c.Theme()
	share := float64(used) / float64(limit)
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(t.Space(3)), style.Align(style.Center), style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.
		Background), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Role(ui.RoleGroup).Label(o.Label)
	return root.Children(func() {
		side, w := t.Space(12), t.Space(1.25)
		ring := ui.Box().Style(style.Width(side), style.Height(side)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Role(ui.RoleProgress).Label(o.Label).Range(0, 1, share)
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		arc := ring.AnimateTo("arc", float32(share), ui.Smooth)
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		ink := ring.AnimateColor("ink", meterInk(share), ui.Snappy)
		ring.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)/2-w
			var track, fill ui.Path
			p.StrokePath(track.Circle(cx, cy, rad), w, style.Palette.Border)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if arc > 0 {
				p.Transform(ui.Rotation(-90).Around(cx, cy), func() { p.StrokePath(fill.Circle(cx, cy, rad).Trim(0, arc), w, ink) })
			}
		}))
		ring.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf("%.0f%%", share*100)).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold))
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Gap(t.Space(0.5))).Children(func() {
			ui.Text(o.Label).Style(style.FontWeight(style.Bold), style.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Tokens, short(used), short(limit))).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted))
			if share >= 0.8 {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				warn := kit.Muted(o.Warning).Style(style.FontSize(t.Rem(0.75)), style.TextColor(meterInk(share)))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(warn, style.Transform{Y: t.Space(1)}, 0)
			}
		})
	})
}

// short writes n as 950, 12.4k or 1.2M.
func short(n int) string {
	switch {
	case n >= 1_000_000:
		return trim(fmt.Sprintf("%.1f", float64(n)/1e6)) + "M"
	case n >= 1000:
		return trim(fmt.Sprintf("%.1f", float64(n)/1e3)) + "k"
	}
	return fmt.Sprint(n)
}

func trim(s string) string {
	if len(s) > 2 && s[len(s)-2:] == ".0" {
		return s[:len(s)-2]
	}
	return s
}
