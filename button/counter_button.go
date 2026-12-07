package button

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CounterButton increments a rolling count badge.
func CounterButton(label string, count *int) ui.Element {
	c := ui.Current()
	if count == nil || *count < 0 {
		panic("button: CounterButton needs a non-negative count")
	}
	t := c.Theme()
	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	root.Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
		kit.Numeric(strconv.Itoa(*count)).Padding(t.Space(0.5), t.Space(1)).Radius(999).Background(s.Palette.Accent.Alpha(0.12))
	})
	// TODO(mygo 1.0): this handler changes (*count), which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		(*count)++
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("CounterButton", "incremented", "count", *count)
	})
	return root
}
