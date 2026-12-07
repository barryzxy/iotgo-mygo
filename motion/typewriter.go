package motion

import (
	"strings"
	"time"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TypewriterOptions tune a Typewriter.
type TypewriterOptions struct {
	// Every is the time per letter; 50 ms.
	Every time.Duration
}

var blink = []ui.Keyframe{{Value: 1}, {At: 500 * time.Millisecond, Value: 1}, {At: 520 * time.Millisecond, Value: 0},
	{At: 1000 * time.Millisecond, Value: 0}, {At: 1020 * time.Millisecond, Value: 1}}

// Typewriter types text letter by letter, ticking per word.
func Typewriter(text string, o TypewriterOptions) ui.Element {
	c := ui.Current()
	if text == "" || o.Every < 0 {
		panic("motion: Typewriter needs text and a positive Every")
	}
	if o.Every == 0 {
		o.Every = 50 * time.Millisecond
	}
	t := c.Theme()
	runes := []rune(text)
	root := ui.Box()
	return root.Children(func() {
		line := ui.Row().Key(text).Style(s.Align(s.Center))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		n := int(line.Keyframes("crychic.type", []ui.Keyframe{{Value: 0},
			{At: time.Duration(len(runes)) * o.Every, Value: float32(len(runes)), Ease: ui.Linear}}))
		shown := string(runes[:n])
		done := len(strings.Fields(shown))
		if n < len(runes) && n > 0 && !unicode.IsSpace(runes[n-1]) && !unicode.IsSpace(runes[n]) {
			done--
		}
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		typed := ui.Local(line, "words", func() int { return 0 })
		for ; *typed < done; *typed++ {
			sound.Play(sound.Tick)
		}
		line.Children(func() {
			ui.Text(shown).Label(text)
			// TODO(mygo 1.0): .Width(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			caret := ui.Box().Style(s.Width(t.Space(0.5)), s.Height(t.Rem(1.2)), s.Radius(t.Space(0.25)), s.Background(s.Palette.Accent))
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			caret.Style(ui.LiveOpacity(caret.Keyframes("blink", blink, forever)))
		})
	})
}
