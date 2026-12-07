package motion

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WordFade fades the words of text in one after another.
func WordFade(text string) ui.Element {
	c := ui.Current()
	words := strings.Fields(text)
	if len(words) == 0 {
		panic("motion: WordFade needs words")
	}
	t := c.Theme()
	root := ui.Box()
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Rem(0.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Key(text).Style(s.Wrap(true), s.Gap(t.Rem(0.3))).Children(func() {
			for i, w := range words {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				e := ui.Text(w)
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
				k := e.Keyframes("crychic.in", arrive, ui.KeyframeOptions{Delay: time.Duration(i) * 90 * time.Millisecond})
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
				e.Style(ui.LiveOpacity(k)).Translate(0, (1-k)*t.Space(1.5))
			}
		})
	})
}
