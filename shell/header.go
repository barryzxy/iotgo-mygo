package shell

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"runtime"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// Header is the floating header's height in DIPs for this frame, clearing
// native window controls and the theme's font size. Content builders pad
// themselves by it; the header itself stays above content for window dragging.
func Header(c *ui.Context) float32 {
	return max(48, c.TitleBar().Height, c.Theme().Rem(3))
}

// Gutter is the shell's one left inset: the room a page leaves between itself
// and the window's edge. The header lines its title up with the same number,
// so the page's first row and the title above it stand on one margin. A frame
// that pads its pages differently says so with SidebarOptions.ContentGutter.
func Gutter() float32 { return 16 }

// header floats one unpainted row over the columns, then the caption layer.
func (f *Frame) header(c *ui.Context, shown, height float32) {
	t := c.Theme()
	bar := c.TitleBar()
	left, captions := leadInset(c), runtime.GOOS == "windows"
	right := max(8, bar.Right)
	if captions {
		right += captionWidth(c)
	}
	page := f.page
	ui.Row(c.Key("header")).Absolute().Top(0).Left(0).Right(0).Height(height).
		AlignItems(ui.Center).Gap(t.Space(1)).Padding(6, right, 6, left).DragWindow().Children(func() {
		if page != nil {
			return
		}
		if f.options.Side == nil {
			f.plainHead(c)
			return
		}
		room := max(0, shown-left-8)
		f.sideHead(c, room)
		ui.Row(c.Key("content-title")).Grow(1).MinWidth(0).FillHeight().Clip().
			Padding(0, 8, 0, f.titleInset(shown, left+room+t.Space(1))).Children(func() {
			if f.options.ContentTitle != nil {
				f.options.ContentTitle(c)
			}
		})
	})
	if captions {
		f.captionButtons(c, height, bar.Right)
	}
}

// plainHead is a plain window's header: its own leading, or the window title.
func (f *Frame) plainHead(c *ui.Context) {
	t := c.Theme()
	if f.leading != nil {
		ui.Row(c.Key("head-leading")).Grow(1).MinWidth(0).FillHeight().AlignItems(ui.Center).Clip().
			Children(func() { f.leading(c) })
	} else {
		f.title(c)
	}
	if f.actions != nil {
		ui.Row(c.Key("head-actions")).Shrink(0).Gap(t.Space(1)).Children(func() { f.actions(c) })
	}
}

// title names the window, following a later SetTitle call.
func (f *Frame) title(c *ui.Context) {
	name := f.options.Title
	if f.host != nil {
		name = f.host.Title()
	}
	if name == "" {
		ui.Spacer(c)
		return
	}
	ui.Row(c.Key("head-title")).Grow(1).MinWidth(0).FillHeight().AlignItems(ui.Center).Clip().Children(func() {
		ui.Text(c, name).Bold().SingleLine().Ellipsis("…")
	})
}

// titleInset pads the header's title so it lands on the page's own left
// margin rather than on the sidebar's edge: the row starts where the
// sidebar's head ends, and this is what the gutter leaves past it.
func (f *Frame) titleInset(shown, start float32) float32 {
	gutter := float32(f.options.ContentGutter)
	if gutter <= 0 {
		gutter = Gutter()
	}
	return max(8, shown+gutter-start)
}

// sideHead keeps the sidebar's own head inside the header, clipped to its room.
func (f *Frame) sideHead(c *ui.Context, room float32) {
	t := c.Theme()
	if room <= 0 {
		return
	}
	toggle := f.options.ShowToggle && f.options.Side != nil
	ui.Row(c.Key("side-head")).Width(room).Shrink(0).FillHeight().AlignItems(ui.Center).Gap(t.Space(1)).
		Clip().Children(func() {
		if toggle {
			label := f.options.ToggleLabel
			if label == "" {
				label = "Toggle sidebar"
			}
			// One button holds the panel both ways, so it sounds like a flip.
			if kit.Clicked(f.toggleButton(c, label, f.open), sound.Toggle) {
				f.SetSideExpanded(!f.open)
			}
		}
		if f.options.SideHeader != nil {
			ui.Row(c.Key("side-head-content")).Gap(6).Grow(1).MinWidth(0).FillHeight().AlignItems(ui.Center).Clip().
				Children(func() { f.options.SideHeader(c) })
		} else if !toggle {
			ui.Spacer(c)
		}
	})
}

// toggleButton is the shell's own fold control. Words come from the host, so
// labels may be empty; the tooltip only names the action when there is one.
func (f *Frame) toggleButton(c *ui.Context, label string, open bool) ui.Element {
	t := c.Theme()
	name := "panel-left-close"
	if !open {
		name = "panel-left-open"
	}
	size := max(28, t.Rem(2))
	b := kit.Press(ui.ButtonBase(c).Label(label).Tooltip(label).Size(size, size).Center().Radius(t.Radius))
	b.Background(b.AnimateColor("bg", t.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy))
	b.Children(func() { ui.Icon(c, icon.Must(name)).Size(theme.IconSizePx, theme.IconSizePx) })
	return b
}

// leadInset clears the native window controls at the header's start.
func leadInset(c *ui.Context) float32 {
	inset := max(8, c.TitleBar().Left)
	if runtime.GOOS == "darwin" && c.TitleBar().Left > 0 {
		inset += 16
	}
	return inset
}
