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
	t := ui.Untrack(c.Theme)
	size("Sticker", &o.Size, t.Space(32))
	root := ui.Box().Style(s.AlignSelf(s.Start)).Label(label).Role(ui.RoleImage)
	rootHot := kit.Hover(root)
	kit.Arrive(root, s.Transform{Scale: 0.5}, 0)
	// 悬停时轻轻歪一下：补间值读 hover 信号，样式每帧跟着走。
	tilt := ui.AnimateTo(func() float32 { return 4 * unit(rootHot.Get()) }, ui.Bouncy)
	root.Style(s.Rotate(tilt.Get))
	return root.Children(func() {
		ui.Image(image).Fit(ui.Contain).Style(s.Width(o.Size), s.Height(o.Size))
	})
}
