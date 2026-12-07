package shell

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"runtime"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Header is the floating header's height in DIPs for this frame, clearing
// native window controls and the theme's font size. Content builders pad
// themselves by it; the header itself stays above content for window dragging.
func Header() float32 {
	c := ui.Current()
	return max(48, c.TitleBar().Height, c.Theme().Rem(3))
}

// Gutter is the shell's one left inset: the room a page leaves between itself
// and the window's edge. The header lines its title up with the same number,
// so the page's first row and the title above it stand on one margin. A frame
// that pads its pages differently says so with SidebarOptions.ContentGutter.
func Gutter() float32 { return 16 }

// header floats one unpainted row over the columns, then the caption layer.
func (f *Frame) header(shown, height float32) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): c.TitleBar() returns a ui.Reader[ui.TitleBar] in 1.0: read it with Get in a binding to follow it
	bar := c.TitleBar()
	left, captions := leadInset(), runtime.GOOS == "windows"
	right := max(8, bar.Right)
	if captions {
		right += captionWidth()
	}
	page := f.page
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(right) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Key("header").Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(height), s.Align(s.Center), s.Gap(t.Space(1)), s.Padding(6, right, 6, left)).DragWindow().Children(func() {
		if page != nil {
			return
		}
		if f.options.Side == nil {
			f.plainHead()
			return
		}
		room := max(0, shown-left-8)
		f.sideHead(room)
		// TODO(mygo 1.0): .Padding(f.titleInset(shown, left+room+t.Space(1))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Key("content-title").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Overflow(s.Clip), s.Padding(0, 8, 0, f.titleInset(shown, left+room+t.Space(1)))).Children(func() {
			if f.options.ContentTitle != nil {
				f.options.ContentTitle()
			}
		})
	})
	if captions {
		f.captionButtons(height, bar.Right)
	}
}

// plainHead is a plain window's header: its own leading, or the window title.
func (f *Frame) plainHead() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if f.leading != nil {
		ui.Row().Key("head-leading").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), s.Overflow(s.Clip)).
			Children(func() { f.leading() })
	} else {
		f.title()
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if f.actions != nil {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Key("head-actions").Style(s.NoShrink(true), s.Gap(t.Space(1))).Children(func() { f.actions() })
	}
}

// title names the window, following a later SetTitle call.
func (f *Frame) title() {
	name := f.options.Title
	if f.host != nil {
		name = f.host.Title()
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if name == "" {
		ui.Spacer()
		return
	}
	ui.Row().Key("head-title").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), s.Overflow(s.Clip)).Children(func() {
		ui.Text(name).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.Ellipsis("…"))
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
func (f *Frame) sideHead(room float32) {
	c := ui.Current()
	t := c.Theme()
	if room <= 0 {
		return
	}
	toggle := f.options.ShowToggle && f.options.Side != nil
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Key("side-head").Style(s.Width(room), s.NoShrink(true), s.Height(s.Fill), s.Align(s.Center), s.Gap(t.Space(1)), s.Overflow(s.Clip)).Children(func() {
		if toggle {
			label := f.options.ToggleLabel
			if label == "" {
				label = "Toggle sidebar"
			}
			// One button holds the panel both ways, so it sounds like a flip.
			kit.Click(f.toggleButton(label, f.open), sound.Toggle, func() {
				f.SetSideExpanded(!f.open)
			})
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if f.options.SideHeader != nil {
			ui.Row().Key("side-head-content").Style(s.Gap(6), s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), s.Overflow(s.Clip)).
				Children(func() { f.options.SideHeader() })
		} else if !toggle {
			ui.Spacer()
		}
	})
}

// toggleButton is the shell's own fold control. Words come from the host, so
// labels may be empty; the tooltip only names the action when there is one.
func (f *Frame) toggleButton(label string, open bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	name := "panel-left-close"
	if !open {
		name = "panel-left-open"
	}
	size := max(28, t.Rem(2))
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(size), s.Height(size)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get))
	b.Children(func() { ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
	return b
}

// leadInset clears the native window controls at the header's start.
func leadInset() float32 {
	c := ui.Current()
	inset := max(8, c.TitleBar().Left)
	if runtime.GOOS == "darwin" && c.TitleBar().Left > 0 {
		inset += 16
	}
	return inset
}
