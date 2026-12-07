package motion

import (
	"fmt"
	"time"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrambleOptions tune a Scramble.
type ScrambleOptions struct {
	Glyphs        string
	Duration      time.Duration
	Speed         time.Duration
	Trigger       int
	Color         s.Color
	ScrambleColor s.Color
}

// Scramble decodes text left to right with random glyphs until settled.
func Scramble(text string, o ScrambleOptions) ui.Element {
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
	col := pickColor(o.Color, s.Palette.Text)
	scCol := pickColor(o.ScrambleColor, s.Palette.TextMuted)
	root := ui.Box().Key(fmt.Sprintf("%s\x00%d", text, o.Trigger)).Label(text)
	pool, runes := []rune(o.Glyphs), []rune(text)
	settle := []ui.Keyframe{{Value: 0}, {At: o.Duration, Value: 1, Ease: ui.Linear}}
	steps := int(o.Duration / max(o.Speed, time.Millisecond))
	settleAnim := ui.Keyframes(settle)
	root.Children(func() {
		if still() {
			ui.Text(text).Style(s.TextColor(col), s.SingleLine(true))
			return
		}
		ui.Text(func() string {
			k := settleAnim.Get()
			tick := int(k * float32(steps))
			n := float32(len(runes))
			out := make([]rune, len(runes))
			for i, r := range runes {
				out[i] = r
				if !unicode.IsSpace(r) && k < float32(i+1)/n {
					out[i] = pool[(i*7+tick*13)%len(pool)]
				}
			}
			return string(out)
		}).Style(s.Dynamic(func() s.Attr {
			k := settleAnim.Get()
			tick := int(k * float32(steps))
			n := float32(len(runes))
			settled := true
			for i, r := range runes {
				if !unicode.IsSpace(r) && k < float32(i+1)/n {
					_ = tick
					settled = false
					break
				}
			}
			tone := col
			if !settled {
				tone = scCol
			}
			return s.TextColor(tone)
		}), s.SingleLine(true))
	})
	return root
}
