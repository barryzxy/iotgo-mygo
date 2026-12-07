package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
func FloatingDialog(c *ui.Context, title string, open *bool, at *ui.Point, o FloatingDialogOptions, content func()) ui.Element {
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
	root := ui.Box(c)
	held := ui.Local(root, "held", func() bool { return false })
	start := ui.Local(root, "start", func() ui.Point { return *at })
	if !*open {
		moved(root, false, "FloatingDialog")
		return root
	}
	ui.Overlay(c, func() {
		frame := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0)
		frame.Children(func() {
			panel := ui.Column(c).Absolute().Left(0).Top(0).Width(width).MaxHeight(maxH).Clip().
				Padding(theme.InsetSection.Pad(c)).Gap(t.Space(2)).Radius(t.Radius).Background(t.Background).
				Border(1, t.Border).Shadow(0, 12, 32, 0, kit.Shade(0.2)).Role(ui.RoleDialog).Label(title)
			room := func() []float32 {
				a, s := frame.LayoutBounds(), panel.LayoutBounds()
				return []float32{a.W, max(0, a.W-s.W), max(0, a.H-s.H)}
			}
			used := room()
			kit.Settle(c, root, used, room)
			drag := ui.DraggableOptions{Animation: ui.Snappy}
			if used[0] > 0 {
				drag.Bounds = &ui.Rect{W: used[1], H: used[2]}
			}
			panel.Draggable(at, drag).Children(func() {
				ui.Row(c).FillWidth().Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, icon.Must("grip-horizontal")).Size(theme.IconSizePx, theme.IconSizePx).TextColor(t.TextMuted).Shrink(0)
					ui.Text(c, title).Bold().FontSize(t.Rem(1.1)).Grow(1).SingleLine()
					shut := kit.Press(ui.ButtonBase(c).Label(o.Close).Tooltip(o.Close).Size(t.Space(8), t.Space(8)).Center().Radius(t.Radius))
					shut.Background(shut.AnimateColor("bg", t.SurfaceHover.Alpha(unit(shut.Hovered())), ui.Snappy)).Children(func() {
						ui.Icon(c, icon.Must("x")).Size(theme.IconSizePx, theme.IconSizePx)
					})
					if shut.Clicked() {
						*open = false
						root.SetChanged()
					}
				})
				content()
			})
			if panel.OverlayShortcut(0, ui.KeyEscape) {
				*open = false
				root.SetChanged()
			}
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
