package form

import (
	"path/filepath"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileFieldOptions tune a FileField.
type FileFieldOptions struct {
	// Empty, Browse and Remove are caller copy.
	Empty, Browse, Remove string
}

// FileField takes a dropped file; browse opens the caller's picker.
func FileField(label string, path *string, o FileFieldOptions) (root, browse ui.Element) {
	c := ui.Current()
	if label == "" || path == nil {
		panic("form: FileField needs a label and a path")
	}
	def(&o.Empty, "Drop a file here")
	def(&o.Browse, "Browse")
	def(&o.Remove, "Remove file")
	t := c.Theme()
	root = ui.Row().Label(label).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius))
	border := s.Palette.Border
	if root.FileDragOver() {
		border = s.Palette.Accent
	}
	root.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return border }, ui.Snappy).Get))
	take(root, path, root.DroppedFiles(), "FileField")
	root.Children(func() {
		ui.Icon(icon.Must("paperclip")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
		if *path == "" {
			ui.Text(o.Empty).Style(s.Grow(1), s.SingleLine(true), s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{})
		} else {
			ui.Text(filepath.Base(*path)).Style(s.Grow(1), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
		}
		cross(o.Remove).OnClick(func() {
			if *path != "" {
				*path = ""
				root.SetChanged()
				sound.Play(sound.Delete)
				kit.Log("FileField", "removed")
			}
		})
		browse = plain(o.Browse)
	})
	kit.Clicked(browse, sound.Open)
	return root, browse
}
