package motion

import "github.com/egoist/mygo/ui"

// MarqueeOptions tune a Marquee.
type MarqueeOptions struct {
	// Speed is DIPs per second; t.Space(10) when zero.
	Speed float32
}

// Marquee loops a row of content; hover pauses it.
func Marquee(o MarqueeOptions, content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("motion: Marquee needs content")
	}
	return marquee(false, positive("Marquee", "Speed", o.Speed, ui.Untrack(c.Theme).Space(10)), content)
}
