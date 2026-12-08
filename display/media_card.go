package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MediaCard is a card whose top image zooms on hover.
func MediaCard(title, body string, image *ui.Bitmap) ui.Element {
	c := ui.Current()
	if image == nil {
		panic("display: MediaCard needs an image")
	}
	t := ui.Untrack(c.Theme)
	hovered := ui.NewSignal(false)
	root := kit.Card().Style(s.Width(s.Fill), s.Overflow(s.Clip)).OnHover(hovered.Set)
	return root.Children(func() {
		img := ui.Image(image).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(t.Rem(8)))
		scale := ui.AnimateTo(func() float32 { return 1 + 0.05*unit(hovered.Get()) }, ui.Snappy)
		img.Style(s.ScaleX(func() float32 { return scale.Get() }), s.ScaleY(func() float32 { return scale.Get() }))
		ui.Column().Style(s.Gap(t.Space(1)), s.Padding(theme.InsetRow.Pad())).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold))
			kit.Muted(body)
		})
	})
}
