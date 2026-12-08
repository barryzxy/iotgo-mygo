package overlay

import (
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DropOverlayOptions tune a DropOverlay.
type DropOverlayOptions struct {
	Text string
}

// DropOverlay veils content while files drag over it.
func DropOverlay(files *[]string, o DropOverlayOptions, content func()) ui.Element {
	root := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
	over := ui.NewSignal(false)
	root.OnFileDragOver(over.Set)
	root.OnFileDrop(func(got []string) {
		if files == nil || len(got) == 0 {
			return
		}
		*files = slices.Clone(got)
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("DropOverlay", "dropped", "count", len(got))
	})
	return dropOverlay(root, files, o, content, over)
}

func dropOverlay(root ui.Element, files *[]string, o DropOverlayOptions, content func(), over *ui.Signal[bool]) ui.Element {
	c := ui.Current()
	if files == nil || content == nil {
		panic("overlay: DropOverlay needs files and content")
	}
	def(&o.Text, "Drop files here")
	t := ui.Untrack(c.Theme)
	cover(root, over, 0, content, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(4)), s.Radius(t.Radius), s.Background(t.Background.Mix(t.Accent, 0.1)), s.BorderWidth(1), s.BorderColor(s.Palette.Accent)).Children(func() {
			bob := ui.Loop(1200*time.Millisecond, ui.Bounce(ui.EaseInOut))
			ui.Icon(icon.Must("upload")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(s.Palette.Accent), s.Y(func() float32 { return -t.Space(1) * bob.Get() }))
			ui.Text(o.Text).Style(s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
		})
	})
	// 只有落下的文件算宿主的值变了：文件在上面掠过、离开，都不报。
	moved(over, "DropOverlay", nil, nil)
	return root
}
