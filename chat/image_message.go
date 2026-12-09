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
	t := ui.Untrack(c.Theme)
	size("ImageMessage", &o.Width, t.Space(60))
	def(&o.Back, "Previous")
	def(&o.Forth, "Next")
	def(&o.Close, "Close")
	w, h := image.Size()
	root := kit.Press(ui.ButtonBase().Label(label).Style(s.AlignSelf(s.Start), s.Width(o.Width), s.Radius(t.Radius*2), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
	rootHot := kit.Hover(root)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	// 放大时轻轻推近：补间值跟着 hover 走。
	zoom := ui.AnimateTo(func() float32 { return 1 + 0.04*unit(rootHot.Get()) }, ui.Snappy)
	// 大图那层自己关自己：它把 open 写回 false，这里听镜像信号补上收场的提示。
	showing := host(open)
	// 收起才响那一声。走 kit.WhenMoved：showing 是宿主指针的镜像，比的是上一趟而不是零值，
	// 翻回关才算一次收起；装配那一趟无论是开是关都不该有声音。
	kit.WhenMoved(showing.Get, func(v, _ bool) {
		if !v {
			sound.Play(sound.Close)
			kit.Log("ImageMessage", "open", false)
		}
	})
	root.Children(func() {
		ui.Image(image).Fit(ui.Cover).Style(s.Width(s.Fill), s.AspectRatio(float32(w)/float32(h)), s.ScaleX(zoom.Get), s.ScaleY(zoom.Get))
		overlay.Lightbox(label, []*ui.Bitmap{image}, nil, new(int), open, overlay.LightboxOptions{Back: o.Back, Forth: o.Forth, Close: o.Close})
	})
	root.OnClick(func() {
		if showing.Peek() {
			return
		}
		showing.Set(true)
		sound.Play(sound.Open)
		kit.Log("ImageMessage", "open", true)
	})
	return root
}
