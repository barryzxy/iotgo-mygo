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
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5))).Role(ui.RoleMeter).Label(o.Label)
	prev := ui.NewSignal[float32](share)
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
		c.After(wait)
	}
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			g := glyph("heart", 14)
			g.TextColor(ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get)
			if share <= 0.25 && hp > 0 {
				s := 1 + 0.15*float32(g.Loop("beat", 900*time.Millisecond, ui.EaseInOut))
				g.Scale(s, s)
			}
			ui.Text(o.Label).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
			kit.Numeric(fmt.Sprintf(o.Count, hp, most)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
		bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(3.5)), style.Radius(999), style.Background(style.Palette.SurfaceHover))
		fill := bar.AnimateTo("fill", share, ui.Snappy)
		lag := bar.AnimateTo("trail", trail, ui.Smooth)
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
