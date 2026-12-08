package motion

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WordRotateOptions tune a WordRotate.
type WordRotateOptions struct {
	Every      time.Duration
	FontSize   float32
	FontWeight int
	Color      s.Color
}

// WordRotate cycles words, each sliding up; Changed marks rotations.
func WordRotate(words []string, o WordRotateOptions) ui.Element {
	c := ui.Current()
	if len(words) == 0 || o.Every < 0 {
		panic("motion: WordRotate needs words and a positive Every")
	}
	for _, w := range words {
		if w == "" {
			panic("motion: WordRotate words need text")
		}
	}
	if o.Every == 0 {
		o.Every = 2 * time.Second
	}
	col := pickColor(o.Color, s.Palette.Text)
	h := ui.Untrack(c.Theme).Rem(1.25)
	if o.FontSize > 0 {
		h = o.FontSize * 1.25
	}
	tick := ui.NewSignal(0)
	var schedule func()
	schedule = func() {
		c.After(o.Every, func() {
			tick.Set(tick.Get() + 1)
			kit.Log("WordRotate", "rotated", "index", tick.Get()%len(words))
			schedule()
		})
	}
	if len(words) > 1 && !still() {
		schedule()
	}
	root := ui.Box().Style(s.Overflow(s.ClipY))
	slide := slideSwap(h)
	return root.Children(func() {
		ui.DynamicOn(tick.Get, func(n int) {
			word := words[n%len(words)]
			st := s.Of(s.TextColor(col), s.SingleLine(true), slide)
			if o.FontSize > 0 {
				st = s.Of(st, s.FontSize(o.FontSize))
			}
			if o.FontWeight > 0 {
				st = s.Of(st, s.FontWeight(o.FontWeight))
			}
			ui.Text(word).Style(st).Key(n)
		})
	})
}
