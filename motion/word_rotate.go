package motion

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// WordRotateOptions tune a WordRotate.
type WordRotateOptions struct {
	// Every is how long each word shows; 2 s.
	Every time.Duration
	// FontSize is the word size; the theme root size when zero.
	FontSize float32
	// FontWeight is the word weight; 500 when zero.
	FontWeight int
	// Color is the word tone; the theme text token when zero.
	Color ui.Color
}

// WordRotate cycles words, each sliding up; Changed marks rotations.
func WordRotate(c *ui.Context, words []string, o WordRotateOptions) ui.Element {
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
	t := c.Theme()
	size, weight := float32(0), 0
	if o.FontSize > 0 {
		size = o.FontSize
	}
	if o.FontWeight > 0 {
		weight = o.FontWeight
	}
	col := pickColor(o.Color, t.Text)
	h := t.Rem(1.25)
	if o.FontSize > 0 {
		h = o.FontSize * 1.25
	}
	root := ui.Box(c).ClipY()
	start := ui.Local(root, "start", func() time.Time { return c.Now() })
	n := int(c.Now().Sub(*start) / o.Every)
	if len(words) > 1 {
		c.After(start.Add(time.Duration(n+1) * o.Every).Sub(c.Now()))
	}
	i := n % len(words)
	last := ui.Local(root, "last", func() int { return n })
	if n != *last {
		*last = n
		kit.Log("WordRotate", "rotated", "index", i)
		root.SetChanged()
	}
	slide := ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Y: h}, Exit: &ui.Motion{Y: -h}}
	return root.Children(func() {
		c.Key(n)
		txt := ui.Text(c, words[i]).TextColor(col).Transition(slide).SingleLine()
		if size > 0 {
			txt = txt.FontSize(size)
		}
		if weight > 0 {
			txt = txt.FontWeight(weight)
		}
	})
}
