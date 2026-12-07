package shell

import (
	"math"
	"runtime"
	"time"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SidebarOptions describes a window and the sidebar-and-content page it opens on.
type SidebarOptions struct {
	// Title names the window. Nil ContentTitle shows it in the header.
	Title string
	// Hidden creates the window unseen, so handlers can be installed first.
	Hidden bool
	// Dimensions are outer DIPs. Zero falls back to 1180x780 over an 880x580 floor.
	Width, Height, MinWidth, MinHeight int
	// StateKey has MyGo remember the window's bounds. Use one key per window kind.
	StateKey string
	// Side builds the sidebar's body, which owns its top inset: use Header(c).
	Side func(*ui.Context)
	// SideHeader builds the sidebar's head, inside the floating header.
	SideHeader func(*ui.Context)
	// SideToolbar builds a fixed bar under Side.
	SideToolbar func(*ui.Context)
	// Content builds the main page.
	Content func(*ui.Context)
	// ContentTitle builds the header's leading area over Content.
	ContentTitle func(*ui.Context)
	// ContentGutter is the left inset the pages pad their content by. The header
	// lines its title up with it. Zero uses Gutter.
	ContentGutter int
	// SideWidth is the opened width; SideMinWidth and SideMaxWidth bound drags.
	// Zero uses 232 and 160, and no maximum.
	SideWidth, SideMinWidth, SideMaxWidth int
	// SideRailWidth is the width a folded sidebar keeps; zero hides it whole.
	SideRailWidth int
	// ShowToggle adds the shell's own fold button at the header's start.
	ShowToggle bool
	// ToggleLabel names that button for the accessibility tree; English when empty.
	ToggleLabel string
	// SideResized reports the width a drag, key or double click left behind.
	SideResized func(width float32)
	// Toasts places the window's toast stack.
	Toasts feedback.ToasterOptions
	// Theme returns this frame's theme and runs every frame, before anything is
	// built, so views need no SetTheme call of their own.
	Theme func(*ui.Context) *ui.Theme
}

// Frame owns window chrome, the sidebar's state and the page on show.
// Call its methods on the UI thread, once MyGo is ready.
type Frame struct {
	window  *mygo.Window
	host    host
	options SidebarOptions
	// leading, actions and behind belong to a plain window's header.
	leading func(*ui.Context)
	actions func(*ui.Context)
	behind  bool
	page    func(*ui.Context)
	open    bool
	width   float32
}

// host is the part of a MyGo window a Frame drives; tests supply a fake.
type host interface {
	Invalidate()
	Minimize()
	ToggleMaximize()
	IsMaximized() bool
	Close()
	Title() string
}

// NewSidebar opens a window with the given sidebar and installs the page.
// It asks for a title-bar material on macOS and Mica with custom caption
// buttons on Windows. Geometry persistence belongs to StateKey alone.
func NewSidebar(o SidebarOptions) *Frame {
	f := newFrame(o)
	f.attach()
	return f
}

// attach opens the native window and keeps its chrome in step with the frame.
func (f *Frame) attach() {
	f.window = mygo.NewWindow(f.nativeOptions())
	f.host = f.window
	if runtime.GOOS == "windows" {
		f.window.OnMaximize(f.refresh)
		f.window.OnUnmaximize(f.refresh)
	}
}

func newFrame(o SidebarOptions) *Frame {
	o.Width, o.Height, o.MinWidth, o.MinHeight = windowSize(o.Width, o.Height, o.MinWidth, o.MinHeight, 1180, 780, 880, 580)
	if o.SideWidth <= 0 {
		o.SideWidth = 232
	}
	if o.SideMinWidth <= 0 {
		o.SideMinWidth = min(160, o.SideWidth)
	}
	o.SideWidth = max(o.SideWidth, o.SideMinWidth)
	if o.SideMaxWidth > 0 {
		o.SideMaxWidth = max(o.SideMaxWidth, o.SideMinWidth)
		o.SideWidth = min(o.SideWidth, o.SideMaxWidth)
	}
	if o.SideRailWidth > 0 {
		o.SideRailWidth = min(max(o.SideRailWidth, 1), o.SideWidth)
	}
	return &Frame{options: o, open: true, width: float32(o.SideWidth)}
}

// windowSize lifts sizes to defaults, then the pair to the floor it carries.
func windowSize(width, height, minWidth, minHeight, dw, dh, mw, mh int) (int, int, int, int) {
	if width <= 0 {
		width = dw
	}
	if height <= 0 {
		height = dh
	}
	if minWidth <= 0 {
		minWidth = mw
	}
	if minHeight <= 0 {
		minHeight = mh
	}
	return max(width, minWidth), max(height, minHeight), minWidth, minHeight
}

func (f *Frame) nativeOptions() mygo.WindowOptions {
	o := f.options
	return mygo.WindowOptions{
		Hidden: o.Hidden, Title: o.Title, Width: o.Width, Height: o.Height,
		MinWidth: o.MinWidth, MinHeight: o.MinHeight, StateKey: o.StateKey,
		TitleBarStyle:        mygo.TitleBarHidden,
		HideWindowButtons:    runtime.GOOS == "windows",
		TrafficLightPosition: &mygo.Point{X: 16, Y: 16},
		Transparent:          runtime.GOOS == "darwin",
		Vibrancy:             vibrancy(),
		Content:              ui.View(f.view),
	}
}

func vibrancy() mygo.Vibrancy {
	switch runtime.GOOS {
	case "darwin":
		return mygo.VibrancySidebar
	case "windows":
		return mygo.VibrancyMica
	default:
		return mygo.VibrancyNone
	}
}

// Window exposes MyGo's own API for events and lifecycle.
func (f *Frame) Window() *mygo.Window { return f.window }

// SetPage replaces the whole page, sidebar included. Nil restores the default.
// A replacement page owns its top inset, so use Header(c) inside it.
func (f *Frame) SetPage(page func(*ui.Context)) {
	f.page = page
	f.refresh()
}

// SideExpanded reports the requested state, which an animation may still follow.
func (f *Frame) SideExpanded() bool { return f.open }

// SetSideExpanded folds the sidebar to its rail, or opens it to its width.
func (f *Frame) SetSideExpanded(open bool) {
	f.open = open
	f.refresh()
}

// SideWidth reports the chosen opened width in DIPs, ignoring clipping.
func (f *Frame) SideWidth() float32 { return f.width }

// SetSideWidth sets that width within the configured bounds. Non-finite values
// are ignored, and this never changes the double-click default.
func (f *Frame) SetSideWidth(width float32) {
	if math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		return
	}
	f.width = clampSide(f.options, width)
	f.refresh()
}

// clampSide holds a width between the option's bounds.
func clampSide(o SidebarOptions, width float32) float32 {
	width = max(float32(o.SideMinWidth), width)
	if o.SideMaxWidth > 0 {
		width = min(width, float32(o.SideMaxWidth))
	}
	return width
}

func (f *Frame) refresh() {
	if f.host != nil {
		// TODO(mygo 1.0): w.Invalidate() only repaints in 1.0, and runs no view again: keep what the view shows in signals, and set them (from a goroutine, in c.Post or w.Update)
		f.host.Invalidate()
	}
}

const sidebarDuration = 220 * time.Millisecond

// view installs the theme, then the chrome, then the toast stack.
func (f *Frame) view() {
	c := ui.Current()
	if f.options.Theme != nil {
		c.SetTheme(f.options.Theme())
	}
	header := Header()
	f.build(header)
	drawToasts(f.options.Toasts, header)
}

// build lays the sidebar and content out, then floats the header over them.
func (f *Frame) build(header float32) {
	c := ui.Current()
	page := f.page
	t := c.Theme()
	// TODO(mygo 1.0): c.Vibrancy() returns a ui.Reader[bool] in 1.0: read it with Get in a binding to follow it
	vibrant := c.Vibrancy()
	// MyGo paints the theme's background on the root unless told otherwise, which
	// would cover the material whole and leave the sidebar the content's colour.
	// The content column below stays opaque, so only the sidebar's strip and the
	// header let the desktop through.
	if vibrant {
		c.Root().Style(s.Background(s.Transparent))
	}
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip))
	if !vibrant {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		root.Style(s.Background(s.Palette.Background.Alpha(1)))
	}
	target := unit(f.open)
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	progress := root.Animate("side", target, sidebarDuration)
	if c.Preferences().ReduceMotion {
		progress = target
	}
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	width, _ := c.Size()
	shown := f.sideWidth(width, progress)
	flip := page != nil
	root.Children(func() {
		ui.Column().Key(flip).Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if flip {
				// TODO(mygo 1.0): .Background(s.Palette.Background.Alpha(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background.Alpha(1))).Children(func() { page() })
				return
			}
			drawSide := f.options.Side != nil && shown > 1
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				if drawSide {
					f.side(shown, t)
				}
				// TODO(mygo 1.0): .Background(s.Palette.Background.Alpha(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(f.inset(header)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Key("content").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Overflow(s.Clip), s.Background(s.Palette.
					Background.Alpha(1)), s.Padding(f.inset(header), 0, 0, 0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						if f.options.Content != nil {
							f.options.Content()
						}
					})
					// Drawn last, over the content, and relative to this column: at
					// the row's left it would mark the window's edge instead.
					if drawSide {
						divider()
					}
				})
			})
		})
		// The header keeps its own layer so content can run under it.
		f.header(shown, header)
		if !flip && f.open && progress == 1 && f.options.Side != nil {
			f.resizeHandle(shown)
		}
	})
}

// inset is the content's top clearance: a plain window sits below its header
// unless ContentBehindHeader asked for the whole height.
func (f *Frame) inset(header float32) float32 {
	if f.options.Side != nil || f.behind {
		return 0
	}
	return header
}

// sideWidth works out this frame's shown sidebar slice, bounded by the window.
func (f *Frame) sideWidth(width, progress float32) float32 {
	full := min(f.width, max(0, width-3))
	if f.options.SideMaxWidth > 0 {
		full = min(full, float32(f.options.SideMaxWidth))
	}
	rail := min(float32(f.options.SideRailWidth), full)
	return rail + (full-rail)*progress
}

// side draws the sidebar column clipped to its shown width.
func (f *Frame) side(shown float32, t *ui.Theme) {
	c := ui.Current()
	column := ui.Column().Key("side").Style(s.Width(shown), s.NoShrink(true), s.Height(s.Fill), s.Overflow(s.Clip))
	// TODO(mygo 1.0): c.Vibrancy() returns a ui.Reader[bool] in 1.0: read it with Get in a binding to follow it
	if !c.Vibrancy() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		column.Style(s.Background(t.Surface.Alpha(1)))
	}
	column.Children(func() {
		inner := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.NoShrink(true)).Disabled(shown <= 1)
		inner.Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
				if f.options.Side != nil {
					f.options.Side()
				}
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if f.options.SideToolbar != nil {
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Toolbar(func() { f.options.SideToolbar() }).Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(t.Space(2)))
			}
		})
	})
}

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}
