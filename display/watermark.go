package display

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Watermark tiles faint text over its content.
func Watermark(text string, content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	fade := ui.Keyframes([]ui.Keyframe{
		{Value: 0},
		{At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
	}, ui.KeyframeOptions{NonMotion: true})
	win := c.Size()
	root := ui.Box()
	return root.Children(func() {
		content()
		overlay := ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip)).PassThrough(true)
		overlay.Style(ui.LiveOpacity(fade)).Children(func() {
			// 平铺的张数由窗口尺寸决定，正是「决定显示什么」的那部分，所以交给
			// Dynamic：视图体只跑一次，直接在里面 win.Get() 只会按首帧尺寸铺一次。
			ui.Dynamic(func() {
				size := win.Get()
				w, h := size.Width, size.Height
				if w <= 0 || h <= 0 {
					return
				}
				stepX, stepY := t.Space(18), t.Space(12)
				for y := float32(0); y < h; y += stepY {
					for x := float32(0); x < w; x += stepX {
						ui.Text(text).Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.TextColor(s.Palette.Text.Alpha(0.06))).Style(s.Rotate(-20)).PassThrough(true)
					}
				}
			})
		})
	})
}
