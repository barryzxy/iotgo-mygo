package motion

import (
	"fmt"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"
)

// ScrambleOptions tune a Scramble.
type ScrambleOptions struct {
	// Glyphs are drawn while letters scramble; A–Z, a–z and 0–9 when empty.
	Glyphs string
	// Duration is how long the whole decode runs; 600ms when zero.
	Duration time.Duration
	// Speed is how often a scrambling letter swaps; 40ms when zero.
	Speed time.Duration
	// Trigger restarts the decode whenever its value changes.
	Trigger int
	// Color is the settled text tone; the theme text token when zero.
	Color ui.Color
	// ScrambleColor is the noise-glyph tone; the theme muted token when zero.
	ScrambleColor ui.Color
}

// Scramble decodes text left to right, cycling random glyphs under each letter
// until it settles. Duration is the total decode, Speed the glyph refresh, and
// Trigger re-runs the effect when it changes. Settled and scrambling letters
// may be colored apart; reduce-motion hosts get the finished text at once.
func Scramble(c *ui.Context, text string, o ScrambleOptions) ui.Element {
	if text == "" {
		panic("motion: Scramble needs text")
	}
	if o.Glyphs == "" {
		o.Glyphs = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	}
	if o.Duration <= 0 {
		o.Duration = 600 * time.Millisecond
	}
	if o.Speed <= 0 {
		o.Speed = 40 * time.Millisecond
	}
	t := c.Theme()
	col := pickColor(o.Color, t.Text)
	scCol := pickColor(o.ScrambleColor, t.TextMuted)

	// Keying on text plus trigger restarts the settle keyframe when either moves.
	root := ui.Box(c.Key(fmt.Sprintf("%s\x00%d", text, o.Trigger))).Label(text)
	pool, runes := []rune(o.Glyphs), []rune(text)
	settle := []ui.Keyframe{{Value: 0}, {At: o.Duration, Value: 1, Ease: ui.Linear}}
	// One glyph swap per Speed step keeps the churn rate independent of Duration.
	steps := int(o.Duration / max(o.Speed, time.Millisecond))

	root.Children(func() {
		if still(c) {
			ui.Text(c, text).TextColor(col).SingleLine()
			return
		}
		k := root.Keyframes("crychic.settle", settle)
		tick := int(k * float32(steps))
		n := float32(len(runes))
		// Build one text node so glyph kerning matches the finished word; the
		// settled head and scrambling tail share the node's single tone.
		out := make([]rune, len(runes))
		settled := true
		for i, r := range runes {
			out[i] = r
			if !unicode.IsSpace(r) && k < float32(i+1)/n {
				out[i] = pool[(i*7+tick*13)%len(pool)]
				settled = false
			}
		}
		tone := col
		if !settled {
			tone = scCol
		}
		ui.Text(c, string(out)).TextColor(tone).SingleLine()
	})
	return root
}
