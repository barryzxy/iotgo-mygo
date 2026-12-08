package chat

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MembersOptions name the two groups.
type MembersOptions struct {
	Online, Offline string
}

// Members lists online and offline groups; a tap picks one.
func Members(label string, online, offline []string, chosen *int, o MembersOptions) ui.Element {
	c := ui.Current()
	total := len(online) + len(offline)
	if label == "" || total == 0 || chosen == nil || *chosen < -1 || *chosen >= total {
		panic(fmt.Sprintf("chat: Members %q needs a label, members and a choice or -1", label))
	}
	for _, n := range online {
		if n == "" {
			panic(fmt.Sprintf("chat: Members %q names must not be empty", label))
		}
	}
	for _, n := range offline {
		if n == "" {
			panic(fmt.Sprintf("chat: Members %q names must not be empty", label))
		}
	}
	def(&o.Online, "Online")
	def(&o.Offline, "Offline")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Role(ui.RoleGroup).Label(label)
	// 选中项是宿主的字段：镜像成信号，行的高亮与勾选才能跟着走。
	picked := host(chosen)
	head := func(title string, n int) {
		kit.Muted(title+" · "+strconv.Itoa(n)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.75)), s.Padding(t.Space(1), t.Space(2)))
	}
	row := func(key string, i int, name string, live bool) {
		b := kit.Press(ui.ButtonBase().Label(name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(func() bool { return picked.Get() == i })).Key(key)
		bHot := kit.Hover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			if picked.Get() == i {
				return s.Palette.Accent.Alpha(0.1)
			}
			return s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
		}, ui.Snappy).Get)).Children(func() {
			dot := s.Palette.TextMuted
			if live {
				dot = s.Palette.Success
			}
			ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.NoShrink(true), s.Radius(999), s.Background(dot))
			ui.Text(name).Style(s.Grow(1), s.SingleLine(true))
		})
		if !live {
			b.Style(ui.LiveOpacity(0.55))
		}
		b.OnClick(func() {
			if picked.Peek() == i {
				return
			}
			picked.Set(i)
			sound.Play(sound.Tap)
			kit.Log("Members", "picked", "index", i)
		})
	}
	return root.Children(func() {
		i := 0
		if len(online) > 0 {
			head(o.Online, len(online))
			for _, n := range online {
				row("on."+n, i, n, true)
				i++
			}
		}
		if len(offline) > 0 {
			head(o.Offline, len(offline))
			for _, n := range offline {
				row("off."+n, i, n, false)
				i++
			}
		}
	})
}
