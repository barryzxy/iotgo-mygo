package motion

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// TextRollOptions tunes the rolling character wave.
type TextRollOptions struct {
	// Duration is one character's roll.
	Duration time.Duration
	// Stagger is the delay between neighbouring characters.
	Stagger time.Duration
	// Trigger restarts the roll whenever it changes.
	Trigger int
	// FontSize is each glyph's size; zero uses twenty-four.
	FontSize float32
	// FontWeight is each glyph's weight; zero uses six hundred.
	FontWeight int
	// Color is the glyph ink; zero takes the theme text.
	Color ui.Color
}

// textRoll is the per-run timing latch stored on the row.
type textRoll struct {
	trigger int
	hovered bool
	start   time.Time
}

// TextRoll runs a dual-layer staggered vertical character wave on mount, on
// hover, or whenever Trigger changes.
//
// Each glyph stacks an outgoing top face over an incoming bottom one; the
// row only asks for frames until the last glyph has landed, so it settles
// still rather than spinning forever.
func TextRoll(c *ui.Context, text string, o TextRollOptions) ui.Element {
	t := c.Theme()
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
	col := pickColor(o.Color, t.Text)
	runes := []rune(text)
	lineH := float32(math.Round(float64(o.FontSize) * 1.25))

	row := ui.Row(c).AlignItems(ui.Center).Cursor(ui.CursorPointer)
	st := ui.Local(row, "crychic.textroll", func() textRoll {
		return textRoll{trigger: o.Trigger, start: c.Now()}
	})
	hov := row.Hovered()
	if st.trigger != o.Trigger || (hov && !st.hovered) {
		st.trigger = o.Trigger
		st.start = c.Now()
	}
	st.hovered = hov

	elapsed := c.Now().Sub(st.start)
	if elapsed < time.Duration(len(runes))*o.Stagger+o.Duration {
		c.AnimationFrame()
	}

	row.Children(func() {
		for i, r := range runes {
			if r == ' ' {
				ui.Box(c.Key(i)).Width(o.FontSize * 0.32).Height(lineH)
				continue
			}
			ch := string(r)
			p := easeRoll(float64(elapsed-time.Duration(i)*o.Stagger) / float64(o.Duration))
			w, _ := c.MeasureText(0, ui.Span{Text: ch, Size: o.FontSize, Weight: o.FontWeight})
			if w <= 0 {
				w = o.FontSize * 0.58
			}
			face := ui.Box(c.Key(i)).Width(w).Height(lineH).Clip()
			face.Children(func() {
				if p < 1 {
					rollFace(c, ch, w, lineH, o.FontSize, o.FontWeight, col, -p*lineH, 1-p*0.75, "top")
				}
				rollFace(c, ch, w, lineH, o.FontSize, o.FontWeight, col, (1-p)*lineH, 0.25+0.75*p, "bot")
			})
		}
	})
	return row
}

// rollFace draws one rolling glyph face at a vertical offset and opacity.
func rollFace(c *ui.Context, ch string, w, lineH, fs float32, fw int, col ui.Color, dy, op float32, key string) {
	ui.Box(c.Key(key)).Absolute().Left(0).Top(0).Width(w).Height(lineH).
		Center().Translate(0, dy).Opacity(op).Children(func() {
		ui.Text(c, ch).FontSize(fs).FontWeight(fw).TextColor(col).SingleLine()
	})
}

// easeRoll clamps x to [0,1] then applies an ease-in-out cubic.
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
