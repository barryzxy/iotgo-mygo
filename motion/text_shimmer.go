package motion

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// TextShimmerOptions tunes the sweep speed and the two text tones.
type TextShimmerOptions struct {
	// Duration is one full left-to-right sweep; zero uses 2s.
	Duration time.Duration
	// BaseColor is the resting text tone; zero uses the muted token.
	BaseColor ui.Color
	// HighlightColor is the swept band tone; zero uses the text token.
	HighlightColor ui.Color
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
