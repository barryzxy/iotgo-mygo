package code

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ErrorOverlayOptions name the close button.
type ErrorOverlayOptions struct {
	Close string
}

// 蒙层淡入淡出；面板额外上下滑一小段，所以位姿也归过渡管。
var overlayFade = style2Animate(180*time.Millisecond, false)
var panelSlide = style2Animate(180*time.Millisecond, true)

func style2Animate(d time.Duration, pose bool) s.Attr {
	return ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: d, Ease: ui.EaseOut}, Opacity: true, Pose: pose})
}

// ErrorOverlay slides a compile error panel down over dimmed content.
func ErrorOverlay(title, detail string, open *bool, o ErrorOverlayOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("code: ErrorOverlay %q needs a title, open and content", title))
	}
	def(&o.Close, "Close")
	t := ui.Untrack(c.Theme)
	// 开关归宿主：轮询把宿主的写入搬进来，点击时同时写信号，当场就关。
	shown := live(func() bool { return *open })
	height := ui.NewSignal[float32](0)
	root := ui.Box().Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Radius(t.Radius))
	// 关掉之后根还占着开时的身高：内容不跟着面板一起塌。
	root.Style(s.MinHeight(func() float32 { return height.Get() + t.Space(4) }))
	root.Children(func() {
		// Content gets its own scope beside the overlay's keys.
		ui.Box().Key("content").Style(s.Width(s.Fill)).Children(content)
		ui.Show(shown.Get, func() {
			ui.Box().Key("scrim").Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Background(s.Palette.Background.Alpha(0.7))).
				Style(overlayFade, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
			panel := ui.Column().Key("panel").Style(s.Position(s.Absolute), s.Top(t.Space(2)), s.Left(t.Space(2)), s.Right(t.Space(2)), s.Background(s.Palette.
				Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Danger.Alpha(0.5)), s.Radius(t.Radius), s.Overflow(s.Clip), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).
				Style(panelSlide, s.Enter(s.Y(-t.Space(6))), s.Exit(s.Y(-t.Space(6)))).
				Role(ui.RoleDialog).Label(title)
			// 量到面板高度就撑开根：关掉时内容不从突然塌陷的位置跳回来。
			ui.Watch(func() float32 { return panel.Size().Get().Height }, func(h, _ float32) {
				if h > 0 {
					height.Set(h)
				}
			})
			panel.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(2), t.Space(2), t.Space(3)), s.Background(s.Palette.
					Danger.Alpha(0.08))).Children(func() {
					ui.Icon(icon.Must("circle-x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.NoShrink(true), s.TextColor(s.Palette.Danger))
					ui.Text(title).Style(s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					shut := round(o.Close, "x").Style(s.Width(t.Space(7)), s.Height(t.Space(7)))
					// 面板在 Show 里，装得比外层晚：点击得挂在这里，
					// 挂在 root.Children 之后只会挂到当时还不存在的句柄上。
					shut.OnClick(func() {
						if shown.Peek() {
							*open = false
							shown.Set(false)
							sound.Play(sound.Close)
							kit.Log("ErrorOverlay", "closed")
						}
					})
				})
				if detail != "" {
					ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(3))).Children(func() {
						for i, line := range linesOf(detail) {
							ink := s.Palette.TextMuted
							if i == 0 {
								ink = s.Palette.Text
							}
							ui.Text(untab(line)).Key(i).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(ink))
						}
					})
				}
			})
		})
	})
	return root
}
