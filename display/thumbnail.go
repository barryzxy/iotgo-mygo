package display

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Thumbnail is a small image with an icon fallback.
func Thumbnail(image *ui.Bitmap, iconName string) ui.Element {
	c := ui.Current()
	if image == nil && iconName == "" {
		panic("display: Thumbnail needs an image or icon")
	}
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Align(s.Center), s.Justify(s.Center)).Size(t.Space(10), t.Space(10))

	root.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if image != nil {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("image")
			img := ui.Image(image).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).ContentTransition(ui.ContentTransition{})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(img, s.Transform{}, 0)
			return
		}
		c.Key("icon")
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(ui.Icon(icon.Must(iconName)).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.TextMuted)), s.Transform{}, 0)
	})
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, s.Transform{}, 0)
}
