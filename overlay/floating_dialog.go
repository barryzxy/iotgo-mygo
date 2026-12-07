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
	// Close names the close button.
	Close string
	// Width is the panel width; the theme's cap when zero.
	Width float32
	// MaxHeight caps the body; the theme's when zero.
	MaxHeight float32
}

// FloatingDialog is a titled card the pointer can drag anywhere over the page.
// Unlike Modal it does not dim the window, so a chart or trace underneath stays
// visible and clickable while the card is open.
func FloatingDialog(title string, open *bool, at *ui.Point, o FloatingDialogOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || open == nil || at == nil || content == nil || !finite(at.X) || !finite(at.Y) {
		panic(fmt.Sprintf("overlay: FloatingDialog %q needs open, a finite place and content", title))
	}
	def(&o.Close, "Close")
	t := c.Theme()
	width := o.Width
	if width == 0 {
		width = t.Space(110)
	}
	maxH := o.MaxHeight
	if maxH == 0 {
		maxH = t.Space(100)
	}
	root := ui.Box()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	held := ui.Local(root, "held", func() bool { return false })
	start := ui.Local(root, "start", func() ui.Point { return *at })
	if !*open {
		moved(root, false, "FloatingDialog")
		return root
	}
	ui.Overlay(func() {
		frame := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0))
		frame.Children(func() {
			// TODO(mygo 1.0): .Width(width) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxHeight(maxH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			panel := ui.Column().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Width(width), style.MaxHeight(maxH), style.Overflow(style.Clip), style.Padding(theme.InsetSection.Pad()), style.Gap(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.
				Background), style.BorderWidth(1), style.BorderColor(style.Palette.
				Border), style.Shadow(style.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: kit.Shade(0.2)})).Role(ui.RoleDialog).Label(title)
			room := func() []float32 {
				a, s := frame.LayoutBounds(), panel.LayoutBounds()
				return []float32{a.W, max(0, a.W-s.W), max(0, a.H-s.H)}
			}
			used := room()
			kit.Settle(root, used, room)
			drag := ui.DraggableOptions{Animation: ui.Snappy}
			if used[0] > 0 {
				drag.Bounds = &ui.Rect{W: used[1], H: used[2]}
			}
			panel.Draggable(at, drag).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
					ui.Icon(icon.Must("grip-horizontal")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.1)), style.Grow(1), style.SingleLine(true))
					shut := kit.Press(ui.ButtonBase().Label(o.Close).Tooltip(o.Close).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius)))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					shut.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(shut.Hovered())) }, ui.Snappy).Get)).Children(func() {
						ui.Icon(icon.Must("x")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
					})
					// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					shut.OnClick(func() {
						*open = false
						root.SetChanged()
					})
				})
				content()
			})
			// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			panel.OverlayShortcut(0, ui.KeyEscape, func() {
				*open = false
				root.SetChanged()
			})
			// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
			if _, _, down := panel.Dragged(); down && !*held {
				*held, *start = true, *at
			}
			if *held && kit.Resting(panel) {
				*held = false
				if *at != *start {
					root.SetChanged()
					sound.Play(sound.Drop)
					kit.Log("FloatingDialog", "moved")
				}
			}
		})
	})
	switch opened, closed := moved(root, *open, "FloatingDialog"); {
	case opened:
		sound.Play(sound.Open)
	case closed:
		sound.Play(sound.Close)
	}
	return root
}
