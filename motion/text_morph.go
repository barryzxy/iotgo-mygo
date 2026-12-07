package motion

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextMorphOptions tune a TextMorph.
type TextMorphOptions struct {
	// Duration is how long one cross-morph takes; 280ms when zero.
	Duration time.Duration
	// FontSize is the glyph size; 15 when zero.
	FontSize float32
	// FontWeight is the glyph weight; 500 when zero.
	FontWeight int
	// Color overrides the resting text colour.
	Color s.Color
}

// textMorphState remembers the two strings being crossed and when it began.
type textMorphState struct {
	current string
	prev    string
	changed time.Time
}

// tmLerp mixes a and b by t.
func tmLerp(a, b, t float32) float32 {
	return a + (b-a)*t
}

// tmEase is an ease-in-out cubic curve for the morph progress.
func tmEase(x float64) float64 {
	if x < 0.5 {
		return 4 * x * x * x
	}
	return 1 - math.Pow(-2*x+2, 3)/2
}

// TextMorph slides shared characters to their new spots while removed
// ones fade out and added ones fade in, morphing one string into the next.
func TextMorph(text string, o TextMorphOptions) ui.Element {
	c := ui.Current()
	if o.Duration <= 0 {
		o.Duration = 280 * time.Millisecond
	}
	if o.FontSize <= 0 {
		o.FontSize = 15
	}
	if o.FontWeight <= 0 {
		o.FontWeight = 500
	}
	col := pickColor(o.Color, s.Palette.Text)
	lineH := float32(math.Round(float64(o.FontSize) * 1.4))
	// TODO(mygo 1.0): .Height(lineH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(s.Height(lineH))

	now := c.Now()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	st := ui.Local(box, "text_morph", func() textMorphState {
		return textMorphState{current: text, prev: text, changed: now.Add(-time.Second)}
	})
	if st.current != text {
		st.prev, st.current, st.changed = st.current, text, now
	}

	p := float32(1)
	if !still() && now.Sub(st.changed) < o.Duration {
		// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
		c.AnimationFrame()
		p = float32(tmEase(float64(now.Sub(st.changed)) / float64(o.Duration)))
	}

	// Measure each string's glyph left edges; spaces get a fixed advance.
	measure := func(rs []rune) ([]float32, float32) {
		xs := make([]float32, len(rs))
		var x float32
		for i, r := range rs {
			xs[i] = x
			if r == ' ' {
				x += o.FontSize * 0.30
				continue
			}
			// TODO(mygo 1.0): c.MeasureText is gone: lay the text out with ui.ShapeText, or its spans with ui.ShapeRichText, and read its Width and Height
			w, _ := c.MeasureText(0, ui.Span{Text: string(r), Style: s.Of(s.FontSize(o.FontSize), s.FontWeight(s.Weight(o.FontWeight)))})
			if w <= 0 {
				w = o.FontSize * 0.55
			}
			x += w
		}
		return xs, x
	}
	curRunes, prevRunes := []rune(st.current), []rune(st.prev)
	curXs, curW := measure(curRunes)
	prevXs, prevW := measure(prevRunes)
	// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
	box.Style(s.Width(tmLerp(prevW, curW, p)))

	// Match shared runes by first unused occurrence, like stable char ids.
	prevUsed := make([]bool, len(prevRunes))
	curMatch := make([]int, len(curRunes))
	for i := range curMatch {
		curMatch[i] = -1
	}
	for i, r := range curRunes {
		for j, pr := range prevRunes {
			if !prevUsed[j] && pr == r {
				prevUsed[j], curMatch[i] = true, j
				break
			}
		}
	}

	box.Children(func() {
		// Unmatched previous characters fade and shrink away.
		if p < 0.99 {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for j, pr := range prevRunes {
				if prevUsed[j] {
					continue
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(fmt.Sprintf("ex-%d", j))
				sc := tmLerp(1, 0.72, p)
				// TODO(mygo 1.0): .Left(prevXs[j]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Height(lineH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				ui.Box().Style(s.Position(s.Absolute), s.Left(prevXs[j]), s.Top(0), s.Height(lineH), s.Align(s.Center), s.Opacity(1-p)).Style(s.ScaleX(sc), s.ScaleY(sc)).Children(func() {
					// TODO(mygo 1.0): .FontSize(o.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .FontWeight(o.FontWeight) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontWeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(col) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(string(pr)).Style(s.FontSize(o.FontSize), s.FontWeight(s.Weight(o.FontWeight)), s.TextColor(col), s.SingleLine(true))
				})
			}
		}
		// Shared characters slide; brand-new ones fade and grow in.
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, r := range curRunes {
			c.Key(fmt.Sprintf("cur-%d", i))
			x, op, sc := curXs[i], float32(1), float32(1)
			if mj := curMatch[i]; mj >= 0 {
				x = tmLerp(prevXs[mj], curXs[i], p)
			} else {
				op, sc = p, tmLerp(0.72, 1, p)
			}
			// TODO(mygo 1.0): .Left(x) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(lineH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Position(s.Absolute), s.Left(x), s.Top(0), s.Height(lineH), s.Align(s.Center), s.Opacity(op)).Style(s.ScaleX(sc), s.ScaleY(sc)).Children(func() {
				// TODO(mygo 1.0): .FontSize(o.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .FontWeight(o.FontWeight) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontWeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(col) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(string(r)).Style(s.FontSize(o.FontSize), s.FontWeight(s.Weight(o.FontWeight)), s.TextColor(col), s.SingleLine(true))
			})
		}
	})
	return box
}
