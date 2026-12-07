package display

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Counter is a big number counting toward its target.
func Counter(target func() int) ui.Element {
	c := ui.Current()
	if target() < 0 {
		panic("display: Counter target must be non-negative")
	}
	t := c.Theme()
	current := ui.NewSignal(0)
	lastTarget := ui.NewSignal(-1)
	progress := ui.AnimateTo(func() float32 { return 1 }, ui.Smooth)
	progress.Jump(0)
	progress.Set(1)
	ui.Watch(target, func(tg, _ int) {
		if tg < 0 {
			panic("display: Counter target must be non-negative")
		}
		if lastTarget.Get() < 0 {
			lastTarget.Set(tg)
			return
		}
		if tg == lastTarget.Get() {
			return
		}
		p := progress.Get()
		from := lastTarget.Get()
		cur := current.Get() + int(math.Round(float64(from-current.Get())*float64(p)))
		if progress.Settled() {
			cur = from
		}
		current.Set(cur)
		lastTarget.Set(tg)
		progress.Jump(0)
		progress.Set(1)
	})
	return ui.Box().Style(s.AlignSelf(s.Start)).Children(func() {
		ui.Text(func() string {
			p := progress.Get()
			cur := current.Get()
			tg := target()
			shown := cur + int(math.Round(float64(tg-cur)*float64(p)))
			if progress.Settled() {
				shown = tg
			}
			return strconv.Itoa(shown)
		}).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(2)), s.FontFeatures("tnum"))
	})
}