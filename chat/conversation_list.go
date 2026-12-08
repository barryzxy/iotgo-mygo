package chat

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Conversation is one row of a ConversationList.
type Conversation struct {
	Name, Last string
	At         time.Time
	Unread     int
	Avatar     *ui.Bitmap
}

// ConversationList shows avatar, name, last line, time and unread.
func ConversationList(label string, items []Conversation, selected *int) ui.Element {
	c := ui.Current()
	if label == "" || len(items) == 0 || selected == nil || *selected < -1 || *selected >= len(items) {
		panic(fmt.Sprintf("chat: ConversationList %q needs a label, items and a choice or -1", label))
	}
	for _, k := range items {
		if k.Name == "" || k.At.IsZero() || k.Unread < 0 {
			panic(fmt.Sprintf("chat: ConversationList %q items need a name, a time and a count", label))
		}
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	// 选中的那一行是宿主的字段：镜像成信号，勾选与底色才跟着换。
	picked := host(selected)
	return root.Children(func() {
		for i, k := range items {
			b := kit.Press(ui.ButtonBase().Label(k.Name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)).Checked(func() bool { return picked.Get() == i })).Key(i)
			bHot := kit.Hover(b)
			kit.Arrive(b, s.Transform{Y: t.Space(1.5)}, time.Duration(i)*30*time.Millisecond)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				if picked.Get() == i {
					return s.Palette.Accent.Alpha(0.1)
				}
				return s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
			}, ui.Snappy).Get)).Children(func() {
				display.Avatar(k.Name, k.Avatar)
				ui.Column().Style(s.Grow(1)).Children(func() {
					ui.Text(k.Name).Style(s.FontWeight(s.Bold), s.SingleLine(true))
					if k.Last != "" {
						kit.Muted(k.Last).Style(s.SingleLine(true), s.FontSize(t.Rem(0.85)))
					}
				})
				ui.Column().Style(s.Align(s.End), s.Gap(t.Space(1)), s.NoShrink(true)).Children(func() {
					kit.Muted(when(k.At)).Style(s.FontSize(t.Rem(0.75)))
					if k.Unread > 0 {
						pill := ui.Box().Style(s.Padding(0, t.Space(1.5)), s.MinHeight(t.Space(4.5)), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.
							Accent), s.TextColor(s.Palette.
							AccentText))
						kit.Arrive(pill, s.Transform{Scale: 0.6}, 0).Children(func() {
							kit.Numeric(strconv.Itoa(k.Unread)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold))
						})
					}
				})
			})
			b.OnClick(func() {
				if picked.Peek() == i {
					return
				}
				picked.Set(i)
				sound.Play(sound.Select)
				kit.Log("ConversationList", "selected", "index", i)
			})
		}
	})
}
