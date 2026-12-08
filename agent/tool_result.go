package agent

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToolResultOptions word the line count and copy.
type ToolResultOptions struct {
	Lines, Copy string
}

// ToolResult is a collapsible result body with copy.
func ToolResult(name, body string, open *bool, o ToolResultOptions) (root, copy ui.Element) {
	c := ui.Current()
	if name == "" || body == "" || open == nil {
		panic(fmt.Sprintf("agent: ToolResult %q needs a name, a body and open", name))
	}
	def(&o.Lines, "%d lines")
	def(&o.Copy, "Copy")
	t := ui.Untrack(c.Theme)
	ogen := extGen(func() bool { return *open })
	lines := strings.Count(strings.TrimRight(body, "\n"), "\n") + 1
	root = ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip))
	var head ui.Element
	root.Children(func() {
		// TODO(mygo 1.0): .PaddingEnd(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PaddingEnd(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.PaddingEnd(t.Space(2))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			head = ui.ButtonBase().Label(name).Style(s.Direction(s.Horizontal), s.Grow(1), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3))).Checked(func() bool { return *open })
			headHot := wireHover(head)
			head.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(headHot.Get())) }, ui.Snappy).Get))
			head.Children(func() {
				ch := ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				turn := ui.AnimateTo(func() float32 { return unit(*open) }, ui.Snappy)
				ch.Style(s.Rotate(func() float32 { return -90 + 90*turn.Get() }))
				ui.Icon(icon.Must("file-output")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Success))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Grow(1), s.SingleLine(true))
				tag(fmt.Sprintf(o.Lines, lines))
			})
			copy = button.CopyButton(o.Copy, body)
		})
		layout.Collapse(func() bool { _ = ogen.Get(); return *open }, func() {
			// TODO(mygo 1.0): .MaxHeight(t.Space(48)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(48)), s.Padding(t.Space(2), t.Space(3)), s.Background(s.Palette.Surface)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(body).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)))
			})
		})
	})
	head.OnClick(func() {
		*open = !*open
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("ToolResult", "open", *open)
	})
	return root, copy
}
