package shell

import (
	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/egoist/mygo/ui"
)

// WindowOptions describes a single-content window: a draggable header over one
// page, with no sidebar. Builders run on the UI thread, once as the window is
// made; what they show follows the state they read through bindings.
type WindowOptions struct {
	// Title names the window and shows in the header until Frame.SetTitle
	// renames it.
	Title string
	// Hidden creates the window unseen, so handlers can be installed first.
	Hidden bool
	// Dimensions are outer DIPs. Zero falls back to 760x560 over a 360x300 floor.
	Width, Height, MinWidth, MinHeight int
	// StateKey has MyGo remember the window's bounds. Use one key per window kind.
	StateKey string
	// Content builds the page, inset below the header by default.
	Content func()
	// ContentBehindHeader runs Content to the window's top, under the header.
	ContentBehindHeader bool
	// HeaderLeading replaces the header's title, e.g. with tabs or a breadcrumb.
	HeaderLeading func()
	// HeaderActions builds trailing controls before the caption buttons.
	HeaderActions func()
	// Toasts places the window's toast stack.
	Toasts feedback.ToasterOptions
	// Theme returns this frame's theme. It is asked for before anything is built,
	// and again whenever what it reads changes, so views need no SetTheme call of
	// their own. 换主题会把内容与头部的宿主部分重画一轮，装配时算好的颜色也跟得上。
	Theme func() *ui.Theme
}

// NewWindow opens a plain window. It hides the standard title bar, keeps the
// native controls on macOS and Linux, and composes caption buttons on Windows.
func NewWindow(o WindowOptions) *Frame {
	f := o.frame()
	f.attach()
	return f
}

// frame builds the same Frame NewWindow opens, without a native window, so a
// host can test a plain layout with its own window stand-in.
func (o WindowOptions) frame() *Frame {
	if o.MinWidth <= 0 {
		o.MinWidth = 360
	}
	if o.MinHeight <= 0 {
		o.MinHeight = 300
	}
	if o.Width <= 0 {
		o.Width = 760
	}
	if o.Height <= 0 {
		o.Height = 560
	}
	o.Width, o.Height = max(o.Width, o.MinWidth), max(o.Height, o.MinHeight)
	f := newFrame(SidebarOptions{
		Title: o.Title, Hidden: o.Hidden, Width: o.Width, Height: o.Height,
		MinWidth: o.MinWidth, MinHeight: o.MinHeight, StateKey: o.StateKey,
		Content: o.Content, ContentBehindHeader: o.ContentBehindHeader,
		HeaderActions: o.HeaderActions, Toasts: o.Toasts, Theme: o.Theme,
	})
	// 尾部那一行和「要不要顶到窗口最上」都在 SidebarOptions 里就交出去了（newFrame 收好），
	// 这里只剩普通窗口才有的头部前导。
	f.leading = o.HeaderLeading
	// 纯内容的窗口没有侧栏，宽度归零，免得 SideWidth 报出一个用不上的 232。
	f.width.Set(0)
	return f
}
