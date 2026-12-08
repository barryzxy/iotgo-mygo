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
	t := ui.Untrack(c.Theme)
	root = ui.Row().Label(label).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius))
	held := ptrString(path)
	over := ui.NewSignal(false)
	// The border reads the drop signal, so the row lights as files come over it
	// without the form wearing a border for each of them.
	border := func() s.Color {
		if over.Get() {
			return s.Palette.Accent
		}
		return s.Palette.Border
	}
	root.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(border, ui.Snappy).Get))
	// The drop hands the paths over once, so the row reads them in the handler
	// and edits its own signal with the first.
	root.OnFileDragOver(func(on bool) { over.Set(on) })
	root.OnFileDrop(func(files []string) { drop(held, files, "FileField") })
	root.Children(func() {
		ui.Icon(icon.Must("paperclip")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
		ui.Show(func() bool { return blank(held.Get()) }, func() {
			ui.Text(o.Empty).Style(s.Grow(1), s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
		}, func() {
			ui.Text(func() string { return filepath.Base(held.Get()) }).Style(s.Grow(1), s.SingleLine(true))
		})
		// The remove button belongs to a held file: drawn while the field is
		// empty it promises a removal there is nothing to take.
		ui.Show(func() bool { return !blank(held.Get()) }, func() {
			kit.Click(cross(o.Remove), sound.Delete, func() {
				held.Set("")
				kit.Log("FileField", "removed")
			})
		})
		browse = plain(o.Browse)
		kit.Click(browse, sound.Open, nil)
	})
	return root, browse
}
