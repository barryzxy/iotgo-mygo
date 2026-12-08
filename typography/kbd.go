package typography

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// keyPressFrames 是一次按下回放的行程。末值回到 0，所以减少动效时停在「已松开」，
// 不会把键帽钉在凹陷处；位移直接写成 DIP，好让 LivePose 拿原值用，省掉一层绑定。
var keyPressFrames = []ui.Keyframe{
	{Value: 0},
	{At: 60 * time.Millisecond, Value: 2, Ease: ui.EaseOut},
	{At: 160 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
}

// onKeyPress 把一次按下变成一次回放。
//
// 旧实现靠每帧重跑视图比对 run 是否前进；1.0 的组件体只跑一次，只能盯住调用方的信号。
// ui.Watch 的 compute 与 apply 都会立即各跑一轮，挂载那次的读数是调用方的既有状态而不是
// 刚刚按下，所以显式跳过第一次 apply，否则键帽一进界面就自己凹一下。
func onKeyPress(pressed *ui.Signal[bool], delay time.Duration, press *ui.Animated) {
	if pressed == nil {
		return
	}
	first := true
	ui.Watch(pressed.Get, func(on, _ bool) {
		if first {
			first = false
			return
		}
		if on {
			press.Play(keyPressFrames, ui.KeyframeOptions{Delay: delay})
		}
	})
}

// keyCap draws one cap and replays its press.
func keyCap(label string, delay time.Duration, pressed *ui.Signal[bool]) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 键帽静止在 0，只有 onKeyPress 用关键帧推它；这里不用 Keyframes 起播，
	// 免得挂载那一轮就多跑一次没人看的补间。
	press := ui.NewAnimated(0, ui.Snappy)
	cap := ui.Row().Style(s.AlignSelf(s.Start), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderColor(s.Palette.
		Border), s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.BorderWidth(1, 1, 2, 1),
		// 键帽下沉是纯位移，交给 LivePose 在绘制时套用：不重排，也不逐帧比较样式。
		ui.LivePose(ui.AnimatedPose{Y: press}))
	onKeyPress(pressed, delay, press)
	return cap.Children(func() { ui.Text(label) })
}

// Kbd is a key cap pressing while its caller says it is down.
func Kbd(label string, pressed *ui.Signal[bool]) ui.Element {
	root := ui.Box()
	return root.Children(func() { keyCap(label, 0, pressed) })
}
