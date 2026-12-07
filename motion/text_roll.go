package motion

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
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
	Color s.Color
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
func TextRoll(text string, o TextRollOptions) ui.Element {
	c := ui.Current()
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

	row := ui.Row().Style(s.Align(s.Center), s.Cursor(s.CursorPointer))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	st := ui.Local(row, "crychic.textroll", func() textRoll {
		return textRoll{trigger: o.Trigger, start: c.Now()}
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	hov := row.Hovered()
	if st.trigger != o.Trigger || (hov && !st.hovered) {
		st.trigger = o.Trigger
		st.start = c.Now()
	}
	st.hovered = hov

	elapsed := c.Now().Sub(st.start)
	if elapsed < time.Duration(len(runes))*o.Stagger+o.Duration {
		// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
		c.AnimationFrame()
	}

	row.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, r := range runes {
			if r == ' ' {
				// TODO(mygo 1.0): .Width(o.FontSize * 0.32) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Height(lineH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Key(i).Style(s.Width(o.FontSize*0.32), s.Height(lineH))
				continue
			}
			ch := string(r)
			p := easeRoll(float64(elapsed-time.Duration(i)*o.Stagger) / float64(o.Duration))
			// TODO(mygo 1.0): c.MeasureText is gone: lay the text out with ui.ShapeText, or its spans with ui.ShapeRichText, and read its Width and Height
			w, _ := c.MeasureText(0, ui.Span{Text: ch, Style: s.Of(s.FontSize(o.FontSize), s.FontWeight(s.Weight(o.FontWeight)))})
			if w <= 0 {
				w = o.FontSize * 0.58
			}
			// TODO(mygo 1.0): .Width(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(lineH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			face := ui.Box().Key(i).Style(s.Width(w), s.Height(lineH), s.Overflow(s.Clip))
			face.Children(func() {
				if p < 1 {
					rollFace(ch, w, lineH, o.FontSize, o.FontWeight, col, -p*lineH, 1-p*0.75, "top")
				}
				rollFace(ch, w, lineH, o.FontSize, o.FontWeight, col, (1-p)*lineH, 0.25+0.75*p, "bot")
			})
		}
	})
	return row
}

// rollFace draws one rolling glyph face at a vertical offset and opacity.
func rollFace(ch string, w, lineH, fs float32, fw int, col s.Color, dy, op float32, key string) {
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	ui.Box().Key(key).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(w), s.Height(lineH), s.Align(s.Center), s.Justify(s.Center), s.Opacity(op)).Style(s.Translate(0, dy)).Children(func() {
		ui.Text(ch).Style(s.FontSize(fs), s.FontWeight(s.Weight(fw)), s.TextColor(col), s.SingleLine(true))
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
