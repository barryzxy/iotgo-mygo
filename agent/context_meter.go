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
func ContextMeter(used func() int, limit int, o ContextMeterOptions) ui.Element {
	c := ui.Current()
	u := used()
	if u < 0 || limit <= 0 || u > limit {
		panic(fmt.Sprintf("agent: ContextMeter needs 0 ≤ used ≤ limit, got %d of %d", u, limit))
	}
	def(&o.Label, "Context window")
	def(&o.Tokens, "%s of %s tokens")
	def(&o.Warning, "Older messages will be summarized")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(t.Space(3)), style.Align(style.Center), style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.
		Background), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Role(ui.RoleGroup)
	ugen := extGen(used)
	return root.Children(func() {
		ui.DynamicOn(ugen.Get, func(int) {
			u := used()
			share := float64(u) / float64(limit)
			side, w := t.Space(12), t.Space(1.25)
			ring := ui.Box().Style(style.Width(side), style.Height(side)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Role(ui.RoleProgress).Range(0, 1, share)
			arc := ui.AnimateTo(func() float32 { return float32(share) }, ui.Smooth)
			ink := ui.AnimateColorTo(func() style.Color { return meterInk(share) }, ui.Snappy)
			ring.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)/2-w
				var track, fill ui.Path
				p.StrokePath(track.Circle(cx, cy, rad), w, style.Palette.Border)
				if a := arc.Get(); a > 0 {
					p.Transform(ui.Rotation(-90).Around(cx, cy), func() { p.StrokePath(fill.Circle(cx, cy, rad).Trim(0, a), w, ink.Get()) })
				}
			}))
			ring.Children(func() {
				kit.Numeric(fmt.Sprintf("%.0f%%", share*100)).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold))
			})
			ui.Column().Style(style.Gap(t.Space(0.5))).Children(func() {
				ui.Text(o.Label).Style(style.FontWeight(style.Bold), style.SingleLine(true))
				kit.Numeric(fmt.Sprintf(o.Tokens, short(u), short(limit))).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted))
				if share >= 0.8 {
					warn := kit.Muted(o.Warning).Style(style.FontSize(t.Rem(0.75)), style.TextColor(meterInk(share)))
					kit.Arrive(warn, style.Transform{Y: t.Space(1)}, 0)
				}
			})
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
