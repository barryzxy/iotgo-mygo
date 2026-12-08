package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Caret is a blinking text caret one line tall.
func Caret() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	e := ui.Box().Style(s.Width(t.Space(0.5)), s.Height(t.Rem(1.25))).Style(s.NoShrink(true), s.Radius(t.Space(0.25)), s.Background(s.Palette.Accent))
	// 1.0 的组件体只运行一次，读不到「当帧」的相位，闪烁改成一段无限循环的 keyframes。
	// 末帧取「可见」：Reduce Motion 下 keyframes 停在最后一帧，光标若在那里消失比不闪更糟。
	// 亮 583 毫秒、灭 477 毫秒，占空比仍是原来 phase<0.55 的那个数。
	blink := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 477 * time.Millisecond, Value: 0},
		{At: 478 * time.Millisecond, Value: 1}, {At: 1060 * time.Millisecond, Value: 1}},
		ui.KeyframeOptions{Repeat: ui.RepeatForever})
	return e.Style(ui.LiveOpacity(blink))
}
