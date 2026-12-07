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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.Justify(s.SpaceBetween)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		edit = kit.Press(ui.ButtonBase().Label(o.Label).Role(ui.RoleLink).Style(s.MinWidth(0), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius)))
		hover := unit(edit.Hovered())
		edit.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.08 * hover) }, ui.Snappy).Get))
		edit.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				glyph("pencil", 14).Style(s.TextColor(s.Palette.Accent)).Rotate(-12 * edit.AnimateTo("tilt", hover, ui.Snappy))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(70)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Label).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.MinWidth(0), s.MaxWidth(t.Space(70)), s.SingleLine(true))
				// TODO(mygo 1.0): .TextColor(s.Palette.Accent.Alpha(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				glyph("external-link", 12).Style(s.TextColor(s.Palette.Accent.Alpha(0.7)))
			})
		})
		edit.OnClick(func() {
			c.OpenURL(url)
			sound.Play(sound.Tap)
			kit.Log("EditLink", "opened")
		})
		if !updated.IsZero() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.MinWidth(0)).Children(func() {
				glyph("clock", 12).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(70)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(o.Updated, updated.Format(o.Date))).Style(s.FontSize(t.Rem(0.74)), s.MinWidth(0), s.MaxWidth(t.Space(70)), s.SingleLine(true))
			})
		}
	})
	return root, edit
}
