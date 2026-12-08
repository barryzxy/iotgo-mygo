package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CallBannerOptions name the join and leave buttons.
type CallBannerOptions struct {
	Join, Leave string
}

// CallBanner is a "call in progress" bar with join.
func CallBanner(title string, joined *bool, o CallBannerOptions) ui.Element {
	c := ui.Current()
	if title == "" || joined == nil {
		panic(fmt.Sprintf("chat: CallBanner %q needs a title and joined", title))
	}
	def(&o.Join, "Join")
	def(&o.Leave, "Leave")
	t := ui.Untrack(c.Theme)
	jb := host(joined)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Role(ui.RoleGroup).Label(title)
	var btn ui.Element
	root.Children(func() {
		beacon := ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.
			Success.Alpha(0.15)), s.TextColor(s.Palette.
			Success))
		// 呼吸是给元素的那一份循环：建件时造一次，透明度读它的进度。
		pulse := ui.Loop(1500*time.Millisecond, ui.Linear)
		beacon.Style(s.Opacity(func() float32 { return 0.6 + 0.4*float32(math.Sin(2*math.Pi*float64(pulse.Get()))) }))
		beacon.Children(func() { ui.Icon(icon.Must("phone")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
		ui.Text(title).Style(s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true))
		// 名字和底色都跟着 joined 走：给按钮绑定，别只在建件时读一次。
		label := func() string {
			if jb.Get() {
				return o.Leave
			}
			return o.Join
		}
		btn = kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)).Checked(func() bool { return jb.Get() }))
		bHot := wireHover(btn)
		btn.Style(s.Background(func() s.Color {
			if jb.Get() {
				return s.Palette.SurfaceHover
			}
			return t.Accent.Mix(t.AccentHover, unit(bHot.Get()))
		}))
		btn.Style(s.TextColor(func() s.Color {
			if jb.Get() {
				return s.Palette.Text
			}
			return s.Palette.AccentText
		})).
			Children(func() {
				ui.Text(label).Style(s.FontWeight(s.Bold), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
	})
	btn.OnClick(func() {
		jb.Set(!jb.Peek())
		sound.Play(sound.Tap)
		kit.Log("CallBanner", "joined", jb.Peek())
	})
	return root
}
