package motion

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextRollOptions tunes the rolling character wave.
type TextRollOptions struct {
	Duration   time.Duration
	Stagger    time.Duration
	Trigger    int
	FontSize   float32
	FontWeight int
	Color      s.Color
}

// TextRoll runs a dual-layer staggered vertical character wave.
func TextRoll(text string, o TextRollOptions) ui.Element {
	if o.Duration <= 0 {
		o.Duration = 420 * time.Millisecond
	}
	if o.Stagger <= 0 {
		o.Stagger = 32 * time.Millisecond
	}
	if o.FontSize <= 0 {
		o.FontSize = 24
	}
	if o.FontWeight <= 0 {
		o.FontWeight = 600
	}
	col := pickColor(o.Color, s.Palette.Text)
	runes := []rune(text)
	lineH := float32(math.Round(float64(o.FontSize) * 1.25))
	glyph := s.Of(s.FontSize(o.FontSize), s.FontWeight(s.Weight(o.FontWeight)))
	span := time.Duration(len(runes))*o.Stagger + o.Duration

	hover := ui.NewSignal(false)
	// 减动就停在跑满那一格：起点在建件时定下，体内不写信号。
	start := time.Duration(0)
	if still() {
		start = span
	}
	phase := ui.NewSignal(start)
	// 一波 rollout 只有一个时钟：逐帧推进，跑满便自己停手。
	clock := ui.OnFrame(func(f ui.Frame) bool {
		next := phase.Peek() + f.Delta
		if next >= span {
			phase.Set(span)
			return false
		}
		phase.Set(next)
		return true
	})

	row := ui.Row().Style(s.Align(s.Center), s.Cursor(s.CursorPointer))
	row.OnHover(func(in bool) { hover.Set(in) })
	// Trigger 是普通值：想重放就换 key 让这一行重挂，而不是在体内回写。
	row.Key(o.Trigger)
	ui.Watch(func() bool { return hover.Get() && !prefersStill() }, func(in, _ bool) {
		if in {
			phase.Set(0)
			clock.Start()
		}
	})

	return row.Children(func() {
		for i, r := range runes {
			if r == ' ' {
				ui.Box().Key(i).Style(s.Width(o.FontSize*0.32), s.Height(lineH))
				continue
			}
			ch := string(r)
			off := time.Duration(i) * o.Stagger
			w := ui.ShapeRichText([]ui.Span{{Text: ch, Style: glyph}}, s.Of(), 0).Width
			if w <= 0 {
				w = o.FontSize * 0.58
			}
			// 每个字的进度都是绑定：时钟走一格，它才跟着滚一格。
			prog := func() float32 { return easeRoll(float64(phase.Get()-off) / float64(o.Duration)) }
			face := ui.Box().Key(i).Style(s.Width(w), s.Height(lineH), s.Overflow(s.Clip))
			face.Children(func() {
				ui.Show(func() bool { return prog() < 1 }, func() {
					rollFace(ch, w, lineH, o.FontSize, o.FontWeight, col, func() float32 { return -prog() * lineH }, func() float32 { return 1 - prog()*0.75 }, "top")
				})
				rollFace(ch, w, lineH, o.FontSize, o.FontWeight, col, func() float32 { return (1 - prog()) * lineH }, func() float32 { return 0.25 + 0.75*prog() }, "bot")
			})
		}
	})
}

func easeRoll(x float64) float32 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	if x < 0.5 {
		return float32(4 * x * x * x)
	}
	f := -2*x + 2
	return float32(1 - f*f*f/2)
}

func rollFace(ch string, w, lineH, fs float32, fw int, col s.Color, dy, op func() float32, key string) {
	ui.Box().Key(key).Style(s.Position(s.Absolute), s.Left(0), s.Width(w), s.Height(lineH), s.Align(s.Center), s.Justify(s.Center), s.Opacity(op), s.Y(dy)).Children(func() {
		ui.Text(ch).Style(s.FontSize(fs), s.FontWeight(s.Weight(fw)), s.TextColor(col), s.SingleLine(true))
	})
}
