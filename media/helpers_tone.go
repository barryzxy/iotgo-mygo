package media

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// white reports whether MIDI note m is a white key.
func white(m int) bool {
	switch m % 12 {
	case 1, 3, 6, 8, 10:
		return false
	}
	return true
}

// pitch is MIDI note m in Hz.
func pitch(m int) float64 { return 440 * math.Pow(2, float64(m-69)/12) }

// named writes MIDI note m as C4 or F#5.
func named(m int) string {
	names := [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}
	return fmt.Sprintf("%s%d", names[m%12], m/12-1)
}

// onStrike runs fn when e is clicked; keyboard activation comes with the
// button base, so Enter and Space need no shortcut of their own.
func onStrike(e ui.Element, fn func()) {
	e.OnClick(fn)
}

// repaintOn redraws el while any of xs moves. 1.0 的 Draw 不跟信号：绘制里读一次
// 补间值不会把元素标脏，外面把值改了画面就停在旧的一格。effect 盯着这些值，
// 动一下就重画一次，settling 再把剩下的帧接上。
func repaintOn(el ui.Element, xs ...*ui.Animated) {
	ui.Effect(func() {
		for _, x := range xs {
			_ = x.Get()
		}
		el.Repaint()
	})
}

// settling asks for another frame while any of xs still moves. 1.0 的 Draw 不跟信号：
// 绘制里读到的动画值不会自己把元素标脏，所以读到还在动的值就得自己催下一帧。
func settling(p *ui.Painter, xs ...*ui.Animated) {
	for _, x := range xs {
		if !x.Settled() {
			p.AnimationFrame()
			return
		}
	}
}

// flash dips to 1 and back per strike: each run of the counter makes it
// jump to 1 and fall back, which the caller reads in a binding.
// 用「跳到 1 再回落」而不是重播关键帧：Keyframes 的第一段从值当前所在处起步，
// 静止在 0 时重播只会一路走 0，闪不起来。
func flash(run *ui.Signal[int]) *ui.Animated {
	dip := ui.NewAnimated(0, ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut})
	ui.Watch(run.Get, func(v, was int) {
		if v != was {
			dip.Jump(1)
			dip.Set(0)
		}
	})
	return dip
}
