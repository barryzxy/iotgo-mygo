package content

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EditLinkOptions word the link; Date is a layout.
type EditLinkOptions struct{ Label, Updated, Date string }

// EditLink opens the page source; cue Tap.
func EditLink(url string, updated time.Time, o EditLinkOptions) (root, edit ui.Element) {
	c := ui.Current()
	def(&o.Label, "Edit this page")
	def(&o.Updated, "Updated %s")
	def(&o.Date, "Jan 2, 2006")
	if strings.TrimSpace(url) == "" {
		panic(fmt.Sprintf("content: EditLink %q needs a url", o.Label))
	}
	t := ui.Untrack(c.Theme)
	root = ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.Justify(s.SpaceBetween)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		edit = kit.Press(ui.ButtonBase().Label(o.Label).Role(ui.RoleLink).Style(s.MinWidth(0), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius)))
		// 悬停是事件，落成信号给底色与转角用。
		hot := wireHover(edit)
		edit.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.08 * unit(hot.Get())) }, ui.Snappy).Get))
		edit.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				// 铅笔在悬停时歪一下，转角是样式属性，绑在悬停读数上。
				glyph("pencil", 14).Style(s.TextColor(s.Palette.Accent),
					s.Rotate(ui.AnimateTo(func() float32 { return -12 * unit(hot.Get()) }, ui.Snappy).Get))
				ui.Text(o.Label).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.MinWidth(0), s.MaxWidth(t.Space(70)), s.SingleLine(true))
				glyph("external-link", 12).Style(s.TextColor(s.Palette.Accent.Alpha(0.7)))
			})
		})
		edit.OnClick(func() {
			c.OpenURL(url)
			sound.Play(sound.Tap)
			kit.Log("EditLink", "opened")
		})
		if !updated.IsZero() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.MinWidth(0)).Children(func() {
				glyph("clock", 12).Style(s.TextColor(s.Palette.TextMuted))
				kit.Muted(fmt.Sprintf(o.Updated, updated.Format(o.Date))).Style(s.FontSize(t.Rem(0.74)), s.MinWidth(0), s.MaxWidth(t.Space(70)), s.SingleLine(true))
			})
		}
	})
	return root, edit
}
