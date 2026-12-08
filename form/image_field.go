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
	t := c.Theme()
	root = ui.Row().Label(label).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center))
	take(root, path, root.DroppedFiles(), "ImageField")
	root.Children(func() {
		frame := ui.Box().Style(s.Width(t.Space(20)), s.Height(t.Space(20))).Style(s.NoShrink(true), s.Radius(t.Radius), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Surface))
		border := s.Palette.Border
		if root.FileDragOver() {
			border = s.Palette.Accent
		}
		frame.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return border }, ui.Snappy).Get)).Children(func() {
			if preview != nil {
				ui.Image(preview).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).ContentTransition(ui.ContentTransition{})
			} else {
				ui.Icon(icon.Must("image")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			}
		})
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(2))).Children(func() {
			if *path == "" {
				kit.Muted(o.Empty)
			}
			ui.Row().Key("actions").Style(s.Gap(t.Space(2))).Children(func() {
				if *path == "" {
					pick = plain(o.Choose)
					return
				}
				pick = plain(o.Replace)
				plain(o.Remove).OnClick(func() {
					*path = ""
					root.SetChanged()
					sound.Play(sound.Delete)
					kit.Log("ImageField", "removed")
				})
			})
		})
	})
	kit.Clicked(pick, sound.Open)
	return root, pick
}
