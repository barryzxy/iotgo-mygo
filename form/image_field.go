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
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Label(label).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center))
	take(root, path, root.DroppedFiles(), "ImageField")
	root.Children(func() {
		frame := ui.Box().Style(s.Width(t.Space(20)), s.Height(t.Space(20))).Style(s.NoShrink(true), s.Radius(t.Radius), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Surface))
		border := s.Palette.Border
		if root.FileDragOver() {
			border = s.Palette.Accent
		}
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		frame.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return border }, ui.Snappy).Get)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if preview != nil {
				ui.Image(preview).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).ContentTransition(ui.ContentTransition{})
			} else {
				ui.Icon(icon.Must("image")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(2))).Children(func() {
			if *path == "" {
				kit.Muted(o.Empty)
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Key("actions").Style(s.Gap(t.Space(2))).Children(func() {
				if *path == "" {
					pick = plain(o.Choose)
					return
				}
				pick = plain(o.Replace)
				// TODO(mygo 1.0): this handler changes *path, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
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
