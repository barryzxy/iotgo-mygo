package overlay

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShareTarget is a label and Lucide icon.
type ShareTarget struct{ Label, Icon string }

// ShareSheetOptions tune a ShareSheet.
type ShareSheetOptions struct {
	Copy, Copied string
}

// ShareSheet offers targets and a link to copy.
func ShareSheet(title, link string, targets []ShareTarget, chosen *int, open *bool, o ShareSheetOptions) ui.Element {
	c := ui.Current()
	if title == "" || link == "" || len(targets) == 0 || chosen == nil || open == nil || *chosen < -1 || *chosen >= len(targets) {
		panic(fmt.Sprintf("overlay: ShareSheet %q needs a link, targets, a choice or -1, and open", title))
	}
	for _, s := range targets {
		if s.Label == "" {
			panic(fmt.Sprintf("overlay: ShareSheet %q targets need labels", title))
		}
		icon.Must(s.Icon)
	}
	def(&o.Copy, "Copy link")
	def(&o.Copied, "Copied")
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	copiedFresh := ui.NewSignal(false)
	var down *leaving
	down = side(root, open, title, bottom(), style.Transform{Y: t.Space(60)}, func() {
		ui.Text(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.1)))
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(3))).FocusGroup(ui.Horizontal).Children(func() {
			for i, s := range targets {
				b := kit.Press(ui.ButtonBase().Label(s.Label).Style(style.Width(t.Space(18)), style.Padding(t.Space(1)), style.Radius(t.Radius))).Key(i)
				bHot := wireHover(b)
				b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
						ui.Box().Style(style.Width(t.Space(12)), style.Height(t.Space(12))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.Accent.Alpha(0.12))).Children(func() {
							ui.Icon(icon.Must(s.Icon)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.Accent))
						})
						ui.Text(s.Label).Style(style.FontSize(t.Rem(0.8)), style.SingleLine(true))
					})
				})
				b.OnClick(func() {
					*chosen = i
					down.Choose()
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("ShareSheet", "shared", "index", i)
				})
			}
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3)), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.
			Border)).Children(func() {
			kit.Muted(link).Style(style.Grow(1), style.SingleLine(true))
			copyLabel := func() string {
				if copiedFresh.Get() {
					return o.Copied
				}
				return o.Copy
			}
			copyBtn := kit.Press(ui.ButtonBase().Label(o.Copy).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius)))
			copyHot := wireHover(copyBtn)
			copyBtn.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(copyHot.Get())) }, ui.Snappy).Get)).Children(func() {
				ui.Text(copyLabel).Style(style.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
			copyBtn.OnClick(func() {
				c.WriteClipboard(link)
				copiedFresh.Set(true)
				c.After(1500*time.Millisecond, func() {
					// 只是把按钮的字换回去：宿主的值没动，就不报变化。
					copiedFresh.Set(false)
				})
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("ShareSheet", "copied")
			})
		})
	}, func() { root.SetChanged() })
	moved(down.Signal, "ShareSheet", nil, nil)
	return root
}
