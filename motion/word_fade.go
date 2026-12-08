package motion

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WordFade fades the words of text in one after another.
func WordFade(text string) ui.Element {
	words := strings.Fields(text)
	if len(words) == 0 {
		panic("motion: WordFade needs words")
	}
	t := ui.Untrack(ui.Current().Theme)
	return ui.Box().Children(func() {
		ui.Row().Key(text).Style(s.Wrap(true), s.Gap(t.Rem(0.3))).Children(func() {
			for i, w := range words {
				word := w
				idx := i
				k := ui.Keyframes(arrive, ui.KeyframeOptions{Delay: time.Duration(idx) * 90 * time.Millisecond})
				ui.Text(word).Key(idx).Style(ui.LiveOpacity(k.Get), s.Y(func() float32 { return (1 - k.Get()) * t.Space(1.5) }))
			}
		})
	})
}
