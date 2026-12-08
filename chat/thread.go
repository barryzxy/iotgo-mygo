package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThreadOptions tune a Thread.
type ThreadOptions struct {
	// One and Many word the count, "%d" taking it.
	One, Many string
}

// Thread shows a reply count that opens a side thread.
func Thread(replies int, open *bool, o ThreadOptions) ui.Element {
	c := ui.Current()
	if replies < 0 || open == nil {
		panic("chat: Thread needs a reply count and open")
	}
	def(&o.One, "%d reply")
	def(&o.Many, "%d replies")
	word := o.Many
	if replies == 1 {
		word = o.One
	}
	label := fmt.Sprintf(word, replies)
	t := ui.Untrack(c.Theme)
	// 开关是宿主的字段：镜像成信号，勾选、底色和箭头的角度都读它。
	opened := host(open)
	root := kit.Press(ui.ButtonBase().Label(label).Style(s.Direction(s.Horizontal), s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius)).Checked(opened.Get))
	rootHot := kit.Hover(root)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return s.Palette.Accent.Alpha(0.12 * unit(rootHot.Get() || opened.Get()))
	}, ui.Snappy).Get)).Style(s.TextColor(s.Palette.Accent))
	turn := ui.AnimateTo(func() float32 { return 90 * unit(opened.Get()) }, ui.Snappy)
	root.Children(func() {
		ui.Icon(icon.Must("message-circle")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		kit.Numeric(label).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.SingleLine(true))
		ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.Rotate(turn.Get))
	})
	root.OnClick(func() {
		opened.Set(!opened.Peek())
		if opened.Peek() {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
		kit.Log("Thread", "open", opened.Peek())
	})
	return root
}
