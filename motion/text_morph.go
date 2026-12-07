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
	Duration   time.Duration
	FontSize   float32
	FontWeight int
	Color      s.Color
}

type textMorphSnap struct {
	current, prev string
	changed       time.Time
}

// TextMorph slides shared characters to new spots while others cross-fade.
func TextMorph(read func() string, o TextMorphOptions) ui.Element {
	c := ui.Current()
	if read == nil {
		panic("motion: TextMorph needs text")
	}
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
	glyph := s.Of(s.FontSize(o.FontSize), s.FontWeight(s.Weight(o.FontWeight)))
	box := ui.Box().Style(s.Height(lineH))
	// 上一段文本记在闭包里：重建那一刻才比得出哪些字要飞、哪些字该淡出。
	var was string
	return box.Children(func() {
		ui.DynamicOn(read, func(text string) {
			prev := was
			was = text
			snap := textMorphSnap{current: text, prev: prev, changed: c.Now()}
			if prev == text {
				snap.changed = c.Now().Add(-time.Second)
			}
			tick := ui.NewSignal(uint64(0))
			paint := func(p float32) {
				measure := func(rs []rune) ([]float32, float32) {
					xs := make([]float32, len(rs))
					var x float32
					for i, r := range rs {
						xs[i] = x
						if r == ' ' {
							x += o.FontSize * 0.30
							continue
						}
						w := ui.ShapeRichText([]ui.Span{{Text: string(r), Style: glyph}}, s.Of(), 0).Width
						if w <= 0 {
							w = o.FontSize * 0.55
						}
						x += w
					}
					return xs, x
				}
				curRunes, prevRunes := []rune(snap.current), []rune(snap.prev)
				curXs, curW := measure(curRunes)
				prevXs, prevW := measure(prevRunes)
				box.Style(s.Width(tmLerp(prevW, curW, p)))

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
				if p < 0.99 {
					for j, pr := range prevRunes {
						if prevUsed[j] {
							continue
						}
						sc := tmLerp(1, 0.72, p)
						ui.Box().Key(fmt.Sprintf("ex-%d", j)).Style(s.Position(s.Absolute), s.Left(prevXs[j]), s.Top(0), s.Height(lineH), s.Align(s.Center), s.Opacity(1-p), s.ScaleX(sc), s.ScaleY(sc)).Children(func() {
							ui.Text(string(pr)).Style(s.FontSize(o.FontSize), s.FontWeight(s.Weight(o.FontWeight)), s.TextColor(col), s.SingleLine(true))
						})
					}
				}
				for i, r := range curRunes {
					x, op, sc := curXs[i], float32(1), float32(1)
					if mj := curMatch[i]; mj >= 0 {
						x = tmLerp(prevXs[mj], curXs[i], p)
					} else {
						op, sc = p, tmLerp(0.72, 1, p)
					}
					ui.Box().Key(fmt.Sprintf("cur-%d", i)).Style(s.Position(s.Absolute), s.Left(x), s.Top(0), s.Height(lineH), s.Align(s.Center), s.Opacity(op), s.ScaleX(sc), s.ScaleY(sc)).Children(func() {
						ui.Text(string(r)).Style(s.FontSize(o.FontSize), s.FontWeight(s.Weight(o.FontWeight)), s.TextColor(col), s.SingleLine(true))
					})
				}
			}
			ui.DynamicOn(tick.Get, func(_ uint64) {
				elapsed := c.Now().Sub(snap.changed)
				p := float32(1)
				if !still() && elapsed < o.Duration {
					p = float32(tmEase(float64(elapsed) / float64(o.Duration)))
				}
				paint(p)
			})
			if !still() {
				ui.OnFrame(func(ui.Frame) bool {
					if c.Now().Sub(snap.changed) >= o.Duration {
						return false
					}
					tick.Set(tick.Get() + 1)
					return true
				})
			}
		})
	})
}

func tmLerp(a, b, t float32) float32 { return a + (b-a)*t }

func tmEase(x float64) float64 {
	if x < 0.5 {
		return 4 * x * x * x
	}
	return 1 - math.Pow(-2*x+2, 3)/2
}
