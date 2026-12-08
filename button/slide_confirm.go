package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SlideConfirmOptions tune a SlideConfirm.
type SlideConfirmOptions struct {
	Width float32
}

// SlideConfirm confirms only when its thumb reaches the end.
func SlideConfirm(label string, o SlideConfirmOptions) ui.Element {
	c := ui.Current()
	if o.Width == 0 {
		o.Width = 256
	}
	t := ui.Untrack(c.Theme)
	thumbSize, inset := t.Space(8), t.Space(1)
	limit := o.Width - 2*inset - thumbSize
	if limit <= 0 {
		panic("button: SlideConfirm width is too small")
	}

	offset := ui.NewSignal(ui.Point{})
	confirmed := ui.NewSignal(false)

	root := ui.Row().Style(
		s.AlignSelf(s.Start), s.Width(o.Width), s.Height(t.Space(10)), s.Padding(inset), s.Gap(t.Space(1)),
		s.Align(s.Center), s.Radius(999), s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip),
	)
	root.Children(func() {
		thumb := ui.Box().Label(" ").Focusable().Style(
			s.Width(thumbSize), s.Height(thumbSize), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.TextColor(s.Palette.AccentText),
		).Disabled(func() bool { return confirmed.Get() })
		thumb.Draggable(offset, ui.DraggableOptions{
			Axis:   s.Horizontal,
			Rigid:  true,
			Bounds: &ui.Rect{W: limit},
			OnSettle: func(at ui.Point) {
				if confirmed.Get() {
					return
				}
				if at.X >= limit*0.8 {
					offset.Set(ui.Point{X: limit})
					confirmed.Set(true)
					sound.Play(sound.Success)
					kit.Log("SlideConfirm", "confirmed")
				} else {
					offset.Set(ui.Point{})
				}
			},
		})
		thumb.Style(
			s.X(func() float32 { return offset.Get().X }),
			s.Background(func() s.Color {
				if confirmed.Get() {
					return s.Palette.Success
				}
				return s.Palette.Accent
			}),
		).Children(func() {
			ui.Icon(func() *ui.SVG {
				if confirmed.Get() {
					return icon.Must("check")
				}
				return icon.Must("chevron-right")
			}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		})
		ui.Text(label).Style(s.Grow(1), s.TextAlign(s.Center))
	})
	return root
}
