package agent

import (
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StreamText shows text token by token with a caret.
func StreamText(text string, done bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(t.Space(1)), style.Align(style.End))
	// 减少动效是窗口偏好，建件读一次：这行字要么逐字出来要么直接给全。
	streaming := !done && !ui.Untrack(c.Preferences).ReduceMotion
	tick := ui.NewSignal(0)
	if streaming {
		start := c.Now()
		const step = 80 * time.Millisecond
		ui.Effect(func() {
			var cancel func()
			var again func()
			again = func() {
				tick.Set(int(c.Now().Sub(start) / step))
				if prefixTokens(text, tick.Get()) != text {
					cancel = c.After(step, again)
				}
			}
			again()
			ui.OnCleanup(func() {
				if cancel != nil {
					cancel()
				}
			})
		})
	}
	return root.Children(func() {
		ui.DynamicOn(tick.Get, func(int) {
			shown := text
			if streaming {
				shown = prefixTokens(text, tick.Peek())
			}
			ui.Text(shown)
			if streaming {
				blink := ui.Loop(time.Second, ui.Linear)
				ui.Box().Style(style.Width(t.Space(0.5)), style.Height(t.Rem(1)), style.NoShrink(true), style.Background(style.Palette.Text), style.Opacity(func() float32 { return unit(blink.Get() < 0.6) }))
			}
		})
	})
}

// prefixTokens returns s through the end of its nth token.
func prefixTokens(s string, n int) string {
	if n <= 0 {
		return ""
	}
	tokens, inWord := 0, false
	for i, r := range s {
		switch {
		case unicode.IsSpace(r):
			if inWord {
				tokens++
				inWord = false
				if tokens == n {
					return s[:i]
				}
			}
		case unspaced(r):
			if inWord {
				tokens++
				inWord = false
				if tokens == n {
					return s[:i]
				}
			}
			tokens++
			if tokens == n {
				return s[:i+utf8.RuneLen(r)]
			}
		default:
			inWord = true
		}
	}
	return s
}

// unspaced reports scripts written without spaces, one token per rune.
func unspaced(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) ||
		(r >= 0x3000 && r <= 0x303f) || (r >= 0xff00 && r <= 0xffef)
}
