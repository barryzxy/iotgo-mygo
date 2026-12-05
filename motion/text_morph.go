package motion

import (
	"fmt"
	"math"
	"time"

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
	Color ui.Color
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
func TextMorph(c *ui.Context, text string, o TextMorphOptions) ui.Element {
	t := c.Theme()
	if o.Duration <= 0 {
		o.Duration = 280 * time.Millisecond
	}
	if o.FontSize <= 0 {
		o.FontSize = 15
	}
	if o.FontWeight <= 0 {
		o.FontWeight = 500
	}
	col := pickColor(o.Color, t.Text)
	lineH := float32(math.Round(float64(o.FontSize) * 1.4))
	box := ui.Box(c).Height(lineH)

	now := c.Now()
	st := ui.Local(box, "text_morph", func() textMorphState {
		return textMorphState{current: text, prev: text, changed: now.Add(-time.Second)}
	})
	if st.current != text {
		st.prev, st.current, st.changed = st.current, text, now
	}

	p := float32(1)
	if !still(c) && now.Sub(st.changed) < o.Duration {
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
			w, _ := c.MeasureText(0, ui.Span{Text: string(r), Size: o.FontSize, Weight: o.FontWeight})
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
	box.Width(tmLerp(prevW, curW, p))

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
			for j, pr := range prevRunes {
				if prevUsed[j] {
					continue
				}
				c.Key(fmt.Sprintf("ex-%d", j))
				sc := tmLerp(1, 0.72, p)
				ui.Box(c).Absolute().Left(prevXs[j]).Top(0).Height(lineH).AlignItems(ui.Center).
					Opacity(1-p).Scale(sc, sc).Children(func() {
					ui.Text(c, string(pr)).FontSize(o.FontSize).FontWeight(o.FontWeight).TextColor(col).SingleLine()
				})
			}
		}
		// Shared characters slide; brand-new ones fade and grow in.
		for i, r := range curRunes {
			c.Key(fmt.Sprintf("cur-%d", i))
			x, op, sc := curXs[i], float32(1), float32(1)
			if mj := curMatch[i]; mj >= 0 {
				x = tmLerp(prevXs[mj], curXs[i], p)
			} else {
				op, sc = p, tmLerp(0.72, 1, p)
			}
			ui.Box(c).Absolute().Left(x).Top(0).Height(lineH).AlignItems(ui.Center).
				Opacity(op).Scale(sc, sc).Children(func() {
				ui.Text(c, string(r)).FontSize(o.FontSize).FontWeight(o.FontWeight).TextColor(col).SingleLine()
			})
		}
	})
	return box
}
