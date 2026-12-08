package motion

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// slidePages keys content by page, sliding in toward the side moved to.
//
// 与 kit.Slide 是同一套做法，差别只在上页值记在哪儿：kit 在视图体内读一次 key，
// 那是个不追踪的订阅读（tt.Untracked 会点出来）；这里把「上一页」和「是否首轮」
// 收进 DynamicOn 的重建回调，key 的读数只发生在它自己的 memo 里。
func slidePages(key *ui.Signal[int], shift float32, content func()) {
	box := ui.Box().Style(style.Overflow(style.Clip))
	var prev int
	first := true
	box.Children(func() {
		ui.DynamicOn(key.Get, func(k int) {
			d := shift
			if ui.Untrack(ui.Current().Direction) == ui.RightToLeft {
				d = -d
			}
			if !first && k < prev {
				d = -d
			}
			first = false
			prev = k
			ui.Column().Key(k).Style(
				style.Enter(style.X(d)),
				style.Exit(style.X(-d)),
				ui.Animate(&ui.Transition{Animation: ui.Bouncy, Pose: true}),
			).Children(content)
		})
	})
}
