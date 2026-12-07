package typography

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mark fades in a search-match highlight.
func Mark(text string) ui.Element {
	e := ui.Text(text)
	// 淡入的关键帧做一次，值绑进属性：s.TextBackground 收 func() Color，元素自己逐帧跟随，
	// 直到停在末值 1。旧写法每帧重跑视图去读元素上的关键帧，1.0 已经没有这条路。
	in := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 160 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	return e.Style(s.TextBackground(func() s.Color { return s.Palette.Warning.Alpha(0.35 * in.Get()) }))
}
