package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Figure 是一张带图注的图，会淡入。
func Figure(image *ui.Bitmap, caption string) ui.Element {
	c := ui.Current()
	if image == nil {
		panic("display: Figure needs an image")
	}
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Children(func() {
		Picture(image, PictureOptions{})
		kit.Arrive(kit.Muted(caption).Style(s.FontSize(t.Rem(0.85))), s.Transform{}, 60*time.Millisecond)
	})
}
