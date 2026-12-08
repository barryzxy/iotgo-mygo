// Package learn holds learning and study components.
package learn

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Background), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.
		Text.Alpha(0.06)}))
	return kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
}

// tile is a tinted icon square.
func tile(mark string, ink style.Color, size float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink))
	return box.Children(func() { glyph(mark, size*0.5) })
}

// meter is a bar filled to share in ink.
func meter(share float32, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1.5)), style.Radius(999), style.Background(style.Palette.SurfaceHover))
	// 条子长出来是一次性相位：走时间基（kit.Ramp），填满就不再索要帧；
	// 颜色按装配时给的值画，不建动画值。
	fill := max(0, min(1, share))
	grow := kit.Ramp(600*time.Millisecond, ui.EaseOut)
	return bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill * grow(p), H: r.H}, ink, 999)
	}))
}

// dot is a small drawn separator between meta texts.
func dot() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Box().Style(style.Width(t.Space(0.75)), style.Height(t.Space(0.75))).Style(style.NoShrink(true), style.Radius(999), style.Background(style.Palette.TextMuted))
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("learn: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// number groups an integer for the current locale.
func number(n any) string {
	c := ui.Current()
	// Region 在 1.0 是 Reader：装配时 Peek 一次取值，再问它格式化用的 locale。
	return i18n.FormatNumber(c.Region().Peek().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
}

// percent rounds done of total; never 100 early, 0 late.
func percent(done, total int) int {
	p := int(math.Round(float64(done) / float64(total) * 100))
	if done < total {
		p = min(p, 99)
	}
	if done > 0 {
		p = max(p, 1)
	}
	return p
}

// ring is a circle path starting at the top, clockwise.
func ring(cx, cy, r float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-r)
	p.CubeTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	p.CubeTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	p.CubeTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	p.CubeTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	return p.Close()
}

// dial is a ring track with an arc to share. Share and ink are read
// as it paints, so a countdown shows without rebuilding the dial.
func dial(size float32, share func() float32, ink func() style.Color, inside func()) ui.Element {
	d := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
	// 与 meter 同理：环张开是一次性相位，按时间推进，画完就静止。
	grow := kit.Ramp(700*time.Millisecond, ui.EaseOut)
	d.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		w := size * 0.1
		cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
		p.StrokePath(ring(cx, cy, rr), w, style.Palette.SurfaceHover)
		if arc := max(0, min(1, share())) * grow(p); arc > 0 {
			p.StrokePath(ring(cx, cy, rr).Trim(0, arc), w, ink())
		}
	}))
	// 弧是画出来的、不是样式：份额或颜色一变就请环重画，否则倒计时会停在第一帧。
	ui.Effect(func() { share(); ink(); d.Repaint() })
	return d.Children(inside)
}

// star is a filled five-point star inside r.
func star(r ui.Rect) *ui.Path {
	var p ui.Path
	cx, cy := r.X+r.W/2, r.Y+r.H*0.54
	outer, inner := min(r.W, r.H)/2, min(r.W, r.H)/5
	for i := range 10 {
		rad := outer
		if i%2 == 1 {
			rad = inner
		}
		th := float64(i) * math.Pi / 5
		x, y := cx+rad*float32(math.Sin(th)), cy-rad*float32(math.Cos(th))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return p.Close()
}

// rating draws five stars filled to score of 5.
func rating(score float64, size float32) {
	ui.Row().Style(style.Gap(size*0.15), style.NoShrink(true)).Children(func() {
		for i := range 5 {
			fill := float32(max(0, min(1, score-float64(i))))
			ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillPath(star(r), style.Palette.TextMuted.Alpha(0.25))
				if fill > 0 {
					p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill, H: r.H}, 0, func() { p.FillPath(star(r), style.Palette.Warning) })
				}
			})
		}
	})
}

// ptrState mirrors a host pointer into a signal: the view is made once, so a
// value the host keeps and this component changes has to live somewhere the
// bindings can read, and the host still owns the answer.
func ptrState[T comparable](ptr *T) *ui.Signal[T] {
	if ptr == nil {
		panic("learn: nil state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ T) { *ptr = v })
	return sig
}

// ptrBool mirrors a host *bool, as ptrState does.
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrState(ptr) }

// ptrInt mirrors a host *int, as ptrState does.
func ptrInt(ptr *int) *ui.Signal[int] { return ptrState(ptr) }

// ptrString mirrors a host *string, as ptrState does. A text field takes this
// one directly, which is why it reads the host before anything else does.
func ptrString(ptr *string) *ui.Signal[string] { return ptrState(ptr) }

// clock formats seconds as m:ss, or h:mm:ss past an hour.
func clock(secs int64) string {
	if secs >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", secs/3600, secs/60%60, secs%60)
	}
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}
