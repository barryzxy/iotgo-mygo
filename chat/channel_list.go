package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Channel is one row of a ChannelList.
type Channel struct {
	Name   string
	Unread int
}

// ChannelList shows "#" channels with unread dots.
func ChannelList(label string, channels []Channel, selected *int) ui.Element {
	c := ui.Current()
	if label == "" || len(channels) == 0 || selected == nil || *selected < -1 || *selected >= len(channels) {
		panic(fmt.Sprintf("chat: ChannelList %q needs a label, channels and a choice or -1", label))
	}
	for _, ch := range channels {
		if ch.Name == "" || ch.Unread < 0 {
			panic(fmt.Sprintf("chat: ChannelList %q channels need a name and a count", label))
		}
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	// 选中的频道是宿主的字段：镜像成信号，勾选、底色和字色才跟着换。
	picked := host(selected)
	return root.Children(func() {
		for i, ch := range channels {
			b := kit.Press(ui.ButtonBase().Label(ch.Name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius)).Checked(func() bool { return picked.Get() == i })).Key(i)
			bHot := kit.Hover(b)
			kit.Arrive(b, s.Transform{Y: t.Space(1.5)}, time.Duration(i)*30*time.Millisecond)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				if picked.Get() == i {
					return s.Palette.Accent.Alpha(0.1)
				}
				return s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
			}, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
				if picked.Get() == i {
					return s.Palette.Accent
				}
				return s.Palette.Text
			}, ui.Snappy).Get)).
				Children(func() {
					ui.Icon(icon.Must("hash")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
					ui.Text(ch.Name).Style(s.Grow(1), s.SingleLine(true))
					if ch.Unread > 0 {
						dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999), s.Background(s.Palette.Accent))
						kit.Arrive(dot, s.Transform{Scale: 0.5}, 0)
					}
				})
			b.OnClick(func() {
				if picked.Peek() == i {
					return
				}
				picked.Set(i)
				sound.Play(sound.Select)
				kit.Log("ChannelList", "selected", "index", i)
			})
		}
	})
}
