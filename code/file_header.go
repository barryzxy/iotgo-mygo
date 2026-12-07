package code

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"path"
	"strings"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileHeaderOptions add a meta line and name the copy action.
type FileHeaderOptions struct {
	// Meta follows the language, as "128 lines · 4.2 KB".
	Meta string
	Copy string
}

// FileHeader is a path, language and actions bar.
func FileHeader(filePath, lang string, o FileHeaderOptions) (root, copy ui.Element) {
	c := ui.Current()
	if filePath == "" || strings.HasSuffix(filePath, "/") {
		panic("code: FileHeader needs a file path")
	}
	def(&o.Copy, "Copy path")
	t := c.Theme()
	dir, base := path.Split(filePath)
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(2), t.Space(2), t.Space(3)), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Radius(t.Radius)).Role(ui.RoleGroup).Label(filePath)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.
			Accent)).Children(func() {
			ui.Icon(icon.Must(glyphFor(base))).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				if dir != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(dir).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.Shrink(1), s.MinWidth(0), s.SingleLine(true))
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(base).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				if lang != "" {
					langChip(lang)
				}
				if o.Meta != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Meta).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				}
			})
		})
		copy = button.CopyButton(o.Copy, filePath)
	})
	copy.OnClick(func() {
		root.SetChanged()
		kit.Log("FileHeader", "copied", "depth", strings.Count(filePath, "/"))
	})
	return root, copy
}
