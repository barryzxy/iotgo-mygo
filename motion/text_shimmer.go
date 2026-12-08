package motion

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextShimmerVariant picks how the shine travels across the text.
type TextShimmerVariant uint8

const (
	ShimmerBand TextShimmerVariant = iota
	ShimmerWave
)

// TextShimmerOptions tunes the sweep speed, the two text tones and the style.
type TextShimmerOptions struct {
	Duration       time.Duration
	BaseColor      s.Color
	HighlightColor s.Color
	Variant        TextShimmerVariant
}

// TextShimmer loops a bright band over muted text.
func TextShimmer(text string, o TextShimmerOptions) ui.Element {
	if text == "" {
		panic("motion: TextShimmer needs text")
	}
	t := ui.Untrack(ui.Current().Theme)
	if o.Duration <= 0 {
		o.Duration = 2 * time.Second
	}
	base := pickColor(o.BaseColor, s.Palette.TextMuted)
	peak := pickColor(o.HighlightColor, s.Palette.Text)

	if o.Variant == ShimmerWave {
		return shimmerWave(text, o, base, peak)
	}

	root := ui.Box().Style(s.AlignSelf(s.Start))
	width := func() []float32 { return []float32{root.LayoutBounds().W} }
	used := width()
	kit.Settle(root, used, width)

	if still() {
		return root.Children(func() {
			ui.Text(text).Style(s.NoWrap(true), s.TextColor(base))
		})
	}
	band := t.Space(10)
	loop := ui.Loop(o.Duration, ui.Linear)
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !prefersStill() {
			p.RepaintNext()
		}
	})
	return root.Children(func() {
		x := func() float32 { return -band + (used[0]+band)*loop.Get() }
		ui.Text(text).Style(s.NoWrap(true), s.TextColor(base), s.Y(func() float32 { _ = loop.Get(); return 0 }))
		ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(0), s.Width(band), s.Overflow(s.ClipX), s.X(x)).Children(func() {
			ui.Text(text).Style(s.NoWrap(true), s.Width(used[0]), s.NoShrink(true), s.TextColor(peak), s.X(func() float32 { return -x() })).Role(ui.RoleNone)
		})
	})
}

func shimmerWave(text string, o TextShimmerOptions, base, peak s.Color) ui.Element {
	if still() {
		return ui.Box().Style(s.AlignSelf(s.Start)).Children(func() {
			ui.Text(text).Style(s.NoWrap(true), s.TextColor(base))
		})
	}
	const spread = 2.2
	runes := []rune(text)
	n := math.Max(float64(len(runes)), 1)
	// 光带扫过全靠循环进度：亮度与位移写成绑定，逐帧自己动，不必每帧重建整行。
	loop := ui.Loop(o.Duration, ui.Linear)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			for i, r := range runes {
				if r == ' ' {
					ui.Box().Key(i).Style(s.Width(ui.Untrack(ui.Current().Theme).Space(2)))
					continue
				}
				glow := func() float32 {
					center := -spread + float64(loop.Get())*(n+2*spread)
					dist := (float64(i) - center) / spread
					return float32(math.Exp(-dist * dist * 1.6))
				}
				ui.Text(string(r)).Key(i).Style(s.NoWrap(true), s.TextColor(func() s.Color { return base.Mix(peak, glow()) }), s.Y(func() float32 { return -2.5 * glow() }), s.ScaleX(func() float32 { return 1 + 0.12*glow() }), s.ScaleY(func() float32 { return 1 + 0.12*glow() }))
			}
		})
	})
}
