package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FloatingDialogOptions tune a FloatingDialog.
type FloatingDialogOptions struct {
	Close     string
	Width     float32
	MaxHeight float32
}

// FloatingDialog is a titled card the pointer can drag anywhere over the page.
func FloatingDialog(title string, open *bool, at *ui.Point, o FloatingDialogOptions, content func()) ui.Element {
	if title == "" || open == nil || at == nil || content == nil || !finite(at.X) || !finite(at.Y) {
		panic(fmt.Sprintf("overlay: FloatingDialog %q needs open, a finite place and content", title))
	}
	def(&o.Close, "Close")
	t := ui.Untrack(ui.Current().Theme)
	width := o.Width
	if width == 0 {
		width = t.Space(110)
	}
	maxH := o.MaxHeight
	if maxH == 0 {
		maxH = t.Space(100)
	}
	root := ui.Box()
	openSig := hostOpen(root, open)
	pos := ptrPoint(at)
	ui.Show(openSig, func() {
		ui.Overlay(func() {
			frame := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0))
			frame.Children(func() {
				panel := ui.Column().Style(style.Position(style.Absolute), style.Left(func() float32 { return pos.Get().X }), style.Top(func() float32 { return pos.Get().Y }), style.Width(width), style.MaxHeight(maxH), style.Overflow(style.Clip), style.Padding(theme.InsetSection.Pad()), style.Gap(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Shadow(style.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: kit.Shade(0.2)})).Role(ui.RoleDialog).Label(title)
				room := func() []float32 {
					a, b := frame.LayoutBounds(), panel.LayoutBounds()
					return []float32{a.W, max(0, a.W-b.W), max(0, a.H-b.H)}
				}
				used := room()
				kit.Settle(root, used, room)
				drag := ui.DraggableOptions{Animation: ui.Snappy}
				if used[0] > 0 {
					drag.Bounds = &ui.Rect{W: used[1], H: used[2]}
				}
				start := pos.Peek()
				drag.OnSettle = func(p ui.Point) {
					if p != start {
						root.SetChanged()
						sound.Play(sound.Drop)
						kit.Log("FloatingDialog", "moved")
						start = p
					}
				}
				panel.Draggable(pos, drag)
				panel.OnShortcut(0, ui.KeyEscape, func() {
					openSig.Set(false)
					root.SetChanged()
				})
				panel.Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
						ui.Icon(icon.Must("grip-horizontal")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
						ui.Text(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.1)), style.Grow(1), style.SingleLine(true))
						shut := kit.Press(ui.ButtonBase().Label(o.Close).Tooltip(o.Close).Style(style.Width(t.Space(8)), style.Height(t.Space(8)), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius)))
						shutHot := wireHover(shut)
						shut.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(shutHot.Get())) }, ui.Snappy).Get)).Children(func() {
							ui.Icon(icon.Must("x")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
						})
						shut.OnClick(func() {
							openSig.Set(false)
							root.SetChanged()
						})
					})
					content()
				})
			})
		})
	})
	moved(openSig, "FloatingDialog", func() { sound.Play(sound.Open) }, func() { sound.Play(sound.Close) })
	return root
}
