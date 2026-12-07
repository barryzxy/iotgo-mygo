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
	BaseColor s.Color
	// HighlightColor is the swept band or wave crest tone; zero uses text.
	HighlightColor s.Color
	// Variant chooses band or wave; band when zero.
	Variant TextShimmerVariant
}

// TextShimmer loops a bright band over muted text. A reduce-motion host sees
// the static resting text instead, so the message never blinks.
func TextShimmer(text string, o TextShimmerOptions) ui.Element {
	c := ui.Current()
	if text == "" {
		panic("motion: TextShimmer needs text")
	}
	t := c.Theme()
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

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if still() {
		return root.Children(func() {
			// TODO(mygo 1.0): .TextColor(base) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(s.NoWrap(true), s.TextColor(base))
		})
	}
	band := t.Space(10)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
	x := -band + (used[0]+band)*root.Loop("crychic.shimmer", o.Duration, ui.Linear)
	return root.Children(func() {
		// TODO(mygo 1.0): .TextColor(base) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.NoWrap(true), s.TextColor(base))
		// TODO(mygo 1.0): .Width(band) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(0), s.Width(band), s.Overflow(s.ClipX)).Style(s.Translate(x, 0)).Children(func() {
			// TODO(mygo 1.0): .Width(used[0]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(peak) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(s.NoWrap(true), s.Width(used[0]), s.NoShrink(true), s.TextColor(peak)).Style(s.Translate(-x, 0)).Role(ui.RoleNone)
		})
	})
}

// shimmerWave is the per-character variant: a gaussian crest runs across the
// glyph indices so each character brightens toward peak, lifts a touch and
// scales up as the crest passes it, then settles back. A reduce-motion host
// still sees the plain muted text.
func shimmerWave(text string, o TextShimmerOptions, base, peak s.Color) ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if still() {
		return ui.Box().Style(s.AlignSelf(s.Start)).Children(func() {
			ui.Text(text).Style(s.NoWrap(true), s.TextColor(base))
		})
	}
	const spread = 2.2
	runes := []rune(text)
	n := math.Max(float64(len(runes)), 1)
	// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
	c.AnimationFrame()
	ms := o.Duration.Milliseconds()
	if ms <= 0 {
		ms = int64(2 * time.Second / time.Millisecond)
	}
	phase := float64(c.Now().UnixMilli()%ms) / float64(ms)
	center := -spread + phase*(n+2*spread)
	return ui.Row().Style(s.Align(s.Center)).Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, r := range runes {
			if r == ' ' {
				// TODO(mygo 1.0): .Width(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Key(i).Style(s.Width(c.Theme().Space(2)))
				continue
			}
			dist := (float64(i) - center) / spread
			k := float32(math.Exp(-dist * dist * 1.6))
			// TODO(mygo 1.0): .TextColor(base.Mix(peak, k)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			ui.Text(string(r)).Key(i).Style(s.NoWrap(true), s.TextColor(base.Mix(peak, k))).Style(s.Translate(0, -2.5*k)).Style(s.ScaleX(1+0.12*k), s.ScaleY(1+0.12*k))
		}
	})
}
