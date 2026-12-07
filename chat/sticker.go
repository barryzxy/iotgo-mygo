package chat

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StickerOptions tune a Sticker.
type StickerOptions struct {
	// Size of the square side; zero gives the default.
	Size float32
}

// Sticker is a large image without a bubble; pops in.
func Sticker(label string, image *ui.Bitmap, o StickerOptions) ui.Element {
	c := ui.Current()
	if label == "" || image == nil {
		panic(fmt.Sprintf("chat: Sticker %q needs a label and an image", label))
	}
	t := c.Theme()
	size("Sticker", &o.Size, t.Space(32))
	root := ui.Box().Style(s.AlignSelf(s.Start)).Label(label).Role(ui.RoleImage)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.5}, 0)
	p := s.Transform{}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if root.Hovered() {
		p.Rotate = 4
	}
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	return root.AnimatePose(p, ui.Bouncy).Children(func() {
		ui.Image(image).Fit(ui.Contain).Style(s.Width(o.Size), s.Height(o.Size))
	})
}
