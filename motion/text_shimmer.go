package motion

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// TextShimmerVariant picks how the shine travels across the text.
type TextShimmerVariant uint8

// The two shimmer styles.
const (
	// ShimmerBand slides a bright clipped band left to right; the default.
	ShimmerBand TextShimmerVariant = iota
	// ShimmerWave brightens, lifts and scales each glyph as a wave passes.
	ShimmerWave
)

// TextShimmerOptions tunes the sweep speed, the two text tones and the style.
type TextShimmerOptions struct {
	// Duration is one full sweep; zero uses 2s.
	Duration time.Duration
	// BaseColor is the resting text tone; zero uses the muted token.
	BaseColor ui.Color
	// HighlightColor is the swept band or wave crest tone; zero uses text.
	HighlightColor ui.Color
	// Variant chooses band or wave; band when zero.
	Variant TextShimmerVariant
}

// TextShimmer loops a bright band over muted text. A reduce-motion host sees
// the static resting text instead, so the message never blinks.
func TextShimmer(c *ui.Context, text string, o TextShimmerOptions) ui.Element {
	if text == "" {
		panic("motion: TextShimmer needs text")
	}
	t := c.Theme()
	if o.Duration <= 0 {
		o.Duration = 2 * time.Second
	}
	base := pickColor(o.BaseColor, t.TextMuted)
	peak := pickColor(o.HighlightColor, t.Text)

	if o.Variant == ShimmerWave {
		return shimmerWave(c, text, o, base, peak)
	}

	root := ui.Box(c).AlignSelf(ui.Start)
	width := func() []float32 { return []float32{root.LayoutBounds().W} }
	used := width()
	kit.Settle(c, root, used, width)

	if still(c) {
		return root.Children(func() {
			ui.Text(c, text).NoWrap().TextColor(base)
		})
	}
	band := t.Space(10)
	x := -band + (used[0]+band)*root.Loop("crychic.shimmer", o.Duration, ui.Linear)
	return root.Children(func() {
		ui.Text(c, text).NoWrap().TextColor(base)
		ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Width(band).ClipX().Translate(x, 0).Children(func() {
			ui.Text(c, text).NoWrap().Width(used[0]).Shrink(0).Translate(-x, 0).TextColor(peak).Role(ui.RoleNone)
		})
	})
}

// shimmerWave is the per-character variant: a gaussian crest runs across the
// glyph indices so each character brightens toward peak, lifts a touch and
// scales up as the crest passes it, then settles back. A reduce-motion host
// still sees the plain muted text.
func shimmerWave(c *ui.Context, text string, o TextShimmerOptions, base, peak ui.Color) ui.Element {
	if still(c) {
		return ui.Box(c).AlignSelf(ui.Start).Children(func() {
			ui.Text(c, text).NoWrap().TextColor(base)
		})
	}
	const spread = 2.2
	runes := []rune(text)
	n := math.Max(float64(len(runes)), 1)
	c.AnimationFrame()
	ms := o.Duration.Milliseconds()
	if ms <= 0 {
		ms = int64(2 * time.Second / time.Millisecond)
	}
	phase := float64(c.Now().UnixMilli()%ms) / float64(ms)
	center := -spread + phase*(n+2*spread)
	return ui.Row(c).AlignItems(ui.Center).Children(func() {
		for i, r := range runes {
			if r == ' ' {
				ui.Box(c).Key(i).Width(c.Theme().Space(2))
				continue
			}
			dist := (float64(i) - center) / spread
			k := float32(math.Exp(-dist * dist * 1.6))
			ui.Text(c, string(r)).Key(i).NoWrap().
				TextColor(base.Mix(peak, k)).
				Translate(0, -2.5*k).
				Scale(1+0.12*k, 1+0.12*k)
		}
	})
}
