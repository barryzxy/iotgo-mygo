package chat

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageMessageOptions tune an ImageMessage.
type ImageMessageOptions struct {
	// Width of the thumbnail; zero gives the default.
	Width              float32
	Back, Forth, Close string
}

// ImageMessage is an image bubble that opens large.
func ImageMessage(label string, image *ui.Bitmap, open *bool, o ImageMessageOptions) ui.Element {
	c := ui.Current()
	if label == "" || image == nil || open == nil {
		panic(fmt.Sprintf("chat: ImageMessage %q needs a label, an image and open", label))
	}
	t := c.Theme()
	size("ImageMessage", &o.Width, t.Space(60))
	def(&o.Back, "Previous")
	def(&o.Forth, "Next")
	def(&o.Close, "Close")
	w, h := image.Size()
	// TODO(mygo 1.0): .Width(o.Width) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Press(ui.ButtonBase().Label(label).Style(s.AlignSelf(s.Start), s.Width(o.Width), s.Radius(t.Radius*2), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	var large ui.Element
	root.Children(func() {
		// TODO(mygo 1.0): .AspectRatio(float32(w) / float32(h)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.AspectRatio(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		img := ui.Image(image).Fit(ui.Cover).Style(s.Width(s.Fill), s.AspectRatio(float32(w)/float32(h)))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		k := 1 + 0.04*img.AnimateTo("zoom", unit(root.Hovered()), ui.Snappy)
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		img.Style(s.ScaleX(k), s.ScaleY(k))
		large = overlay.Lightbox(label, []*ui.Bitmap{image}, nil, new(int), open, overlay.LightboxOptions{Back: o.Back, Forth: o.Forth, Close: o.Close})
	})
	switch {
	case !*open && kit.Clicked(root, sound.Open):
		*open = true
		root.SetChanged()
		kit.Log("ImageMessage", "open", true)
	case large.Changed():
		root.SetChanged()
		sound.Play(sound.Close)
		kit.Log("ImageMessage", "open", *open)
	}
	return root
}
