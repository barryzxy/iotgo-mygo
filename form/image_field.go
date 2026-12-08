package form

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageFieldOptions tune an ImageField.
type ImageFieldOptions struct {
	// Empty, Choose, Replace and Remove are caller copy.
	Empty, Choose, Replace, Remove string
}

// ImageField previews the caller's decoded image; pick opens its picker.
func ImageField(label string, path *string, preview *ui.Bitmap, o ImageFieldOptions) (root, pick ui.Element) {
	c := ui.Current()
	if label == "" || path == nil {
		panic("form: ImageField needs a label and a path")
	}
	def(&o.Empty, "Drop an image")
	def(&o.Choose, "Choose image")
	def(&o.Replace, "Replace")
	def(&o.Remove, "Remove image")
	t := ui.Untrack(c.Theme)
	root = ui.Row().Label(label).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center))
	held := ptrString(path)
	over := ui.NewSignal(false)
	// The frame lights while files come over the row, and takes them as they
	// are dropped, the same way the file field does.
	root.OnFileDragOver(func(on bool) { over.Set(on) })
	root.OnFileDrop(func(files []string) { drop(held, files, "ImageField") })
	root.Children(func() {
		border := func() s.Color {
			if over.Get() {
				return s.Palette.Accent
			}
			return s.Palette.Border
		}
		frame := ui.Box().Style(s.Width(t.Space(20)), s.Height(t.Space(20))).Style(s.NoShrink(true), s.Radius(t.Radius), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(border, ui.Snappy).Get))
		frame.Children(func() {
			// The bitmap is the caller's own decode: it is what the field shows
			// until the caller hands over another one, so it is read but once.
			if preview != nil {
				ui.Image(preview).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			} else {
				ui.Icon(icon.Must("image")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			}
		})
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(2))).Children(func() {
			ui.Show(func() bool { return blank(held.Get()) }, func() { kit.Muted(o.Empty) })
			ui.Row().Key("actions").Style(s.Gap(t.Space(2))).Children(func() {
				ui.Show(func() bool { return blank(held.Get()) }, func() {
					pick = plain(o.Choose)
					pick.OnClick(func() { sound.Play(sound.Open) })
				}, func() {
					pick = plain(o.Replace)
					pick.OnClick(func() { sound.Play(sound.Open) })
					plain(o.Remove).OnClick(func() {
						held.Set("")
						sound.Play(sound.Delete)
						kit.Log("ImageField", "removed")
					})
				})
			})
		})
	})
	return root, pick
}
