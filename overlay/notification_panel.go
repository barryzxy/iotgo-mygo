package overlay

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Notice 是one notification。
type Notice struct {
	Title, Text string
	Unread      bool
}

// NoticeGroup 是titled group of notices。
type NoticeGroup struct {
	Title   string
	Notices []Notice
}

// NotificationPanelOptions 调整 NotificationPanel。
type NotificationPanelOptions struct {
	// Empty 显示when there are no notices。
	Empty string
}

// NotificationPanel 是bell opening grouped notices。
func NotificationPanel(label string, groups []NoticeGroup, open *bool, o NotificationPanelOptions) ui.Element {
	c := ui.Current()
	if label == "" || open == nil {
		panic(fmt.Sprintf("overlay: NotificationPanel %q needs open", label))
	}
	unread, total := 0, 0
	for _, g := range groups {
		if g.Title == "" {
			panic(fmt.Sprintf("overlay: NotificationPanel %q groups need titles", label))
		}
		for _, n := range g.Notices {
			total++
			if n.Unread {
				unread++
			}
		}
	}
	def(&o.Empty, "You're all caught up")
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	openSig := hostOpen(root, open)
	root.Children(func() {
		bell := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(9)), s.Height(t.Space(9)), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))).Expanded(openSig)
		bellHot := wireHover(bell)
		bell.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(openSig.Get() || bellHot.Get())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("bell")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			if unread > 0 {
				badge := ui.Box().Style(s.Position(s.Absolute), s.Top(t.Space(0.5)), s.InsetEnd(t.Space(0.5)), s.Padding(0, t.Space(1)), s.Radius(999), s.Background(s.Palette.
					Danger), s.TextColor(s.Palette.
					AccentText), s.FontSize(t.Rem(0.65))).Key("count")
				kit.Arrive(badge, s.Transform{Scale: 0.4}, 0).Children(func() {
					kit.Numeric(strconv.Itoa(unread)).Style(s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{Numeric: true})
				})
			}
		})
		bell.OnClick(func() {
			openSig.Set(!openSig.Get())
			root.SetChanged()
		})
		ui.PopoverBase(bell, openSig, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.Width(t.Space(84))).Style(s.Padding(theme.InsetCard.Pad())).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
				if total == 0 {
					kit.Muted(o.Empty).Style(s.Padding(t.Space(3)))
					return
				}
				for g, grp := range groups {
					if len(grp.Notices) == 0 {
						continue
					}
					kit.Muted(grp.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.75)), s.Padding(t.Space(1), t.Space(2))).Key(g)
					for i, n := range grp.Notices {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetBar.Pad()), s.Align(s.Start), s.Radius(t.Radius)).Children(func() {
							dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Margin(t.Space(1.5), 0, 0, 0), s.NoShrink(true), s.Radius(999))
							// Unread 是随 groups 传进来的快照：名单换了宿主得重建整件，这里没有要跟的信号。
							// 包一层 AnimateColorTo 只会把一次性的着色记成「跑过一轮就再不跑」的巡检。
							dot.Style(s.Background(s.Palette.Accent.Alpha(unit(n.Unread))))
							ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
								ui.Text(n.Title).Style(s.FontWeight(s.Bold))
								kit.Muted(n.Text).Style(s.FontSize(t.Rem(0.85)))
							})
						}).Key(fmt.Sprint(g, "/", i))
					}
				}
			})
		})
		onClosed(openSig, func() { root.SetChanged() })
	})
	moved(openSig, "NotificationPanel", func() { sound.Play(sound.Open) }, nil)
	return root
}
