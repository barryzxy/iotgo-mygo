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
	t := ui.Untrack(c.Theme)
	current := ui.NewSignal(0)
	lastTarget := ui.NewSignal(-1)
	progress := ui.NewAnimated(0, ui.Smooth)
	// 起头那一遍从 0 跑到 1：0.11.1 的视图每帧重建，可以在造的当下先 Jump(0) 再
	// Set(1)；1.0 的视图只跑一次，把这一笔推到挂载后的下一帧去写，视图体内不写信号。
	stopIntro := c.After(0, func() { progress.Set(1) })
	ui.OnCleanup(stopIntro)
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
