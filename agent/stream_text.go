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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(t.Space(1)), style.Align(style.End))
	shown := text
	streaming := !done && !c.Preferences().ReduceMotion
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if streaming {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		since := ui.Local(root, "since", func() time.Time { return c.Now() })
		const step = 80 * time.Millisecond
		n := int(c.Now().Sub(*since) / step)
		shown = prefixTokens(text, n)
		if len(shown) < len(text) {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(step)
		} else {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(time.Second)
		}
	}
	return root.Children(func() {
		ui.Text(shown)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if streaming {
			// TODO(mygo 1.0): .Width(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			caret := ui.Box().Style(style.Width(t.Space(0.5)), style.Height(t.Rem(1)), style.NoShrink(true), style.Background(style.Palette.Text))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			ph := float64(caret.Loop("blink", time.Second, ui.Linear))
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			caret.Style(ui.LiveOpacity(unit(ph < 0.6)))
		}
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
