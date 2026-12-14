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
	// Side builds the sidebar's body, which owns its top inset: start it with
	// Header to clear the floating header. The exception is load-bearing, and only
	// about this column: SideHeader draws the sidebar's head inside the floating
	// header, so the column runs to the window's top and its body has to step down
	// on its own. Content needs no such padding (see ContentBehindHeader).
	Side func()
	// SideHeader builds the sidebar's head, inside the floating header.
	SideHeader func()
	// SideToolbar builds a fixed bar under Side.
	SideToolbar func()
	// Content builds the main page, inset below the floating header unless
	// ContentBehindHeader asks for the whole height.
	Content func()
	// ContentBehindHeader runs Content to the window's top, under the header. It is
	// the sidebar shell's same switch as WindowOptions.ContentBehindHeader: wanting
	// the whole height is what a page asks for, never a side effect of which shell
	// it happens to sit in.
	ContentBehindHeader bool
	// ContentTitle builds the header's leading area over Content.
	ContentTitle func()
	// HeaderActions builds trailing controls in the header, before the caption
	// buttons, at the end of the row ContentTitle starts. It is the sidebar shell's
	// same slot as WindowOptions.HeaderActions: whoever says who is signed in, or
	// opens a window of its own, answers from the header rather than from a page.
	HeaderActions func()
	// ContentGutter is the left inset the pages pad their content by. The header
	// lines its title up with it. Zero uses Gutter.
	ContentGutter int
	// SideWidth 是the opened width; SideMinWidth and SideMaxWidth bound drags。
	// Zero uses 232 and 160, and no maximum.
	SideWidth, SideMinWidth, SideMaxWidth int
	// SideRailWidth 是the width a folded sidebar keeps; zero hides it whole。
	SideRailWidth int
	// ShowToggle adds the shell's own fold button at the header's start.
	ShowToggle bool
	// ToggleLabel names that button for the accessibility tree; English when empty.
	ToggleLabel string
	// SideResized reports the width a drag, key or double click left behind.
	SideResized func(width float32)
	// Toasts places the window's toast stack.
	Toasts feedback.ToasterOptions
	// Theme returns this frame's theme. It is asked for before anything is
	// built, and again whenever what it reads changes, so views need no
	// SetTheme call of their own.
	//
	// 换主题会把页面（含侧栏、覆盖页与头部的宿主内容）重画一轮，所以装配时算好的
	// theme.Palette() 颜色与 bodyTheme() 间距也跟得上。代价是那一块的节点从头搭：
	// Enter 姿态会重走，滚动位置也回到顶部——想把位置留下来，就把
	// ui.NewScrollState() 建在宿主手里交给 layout.ScrollArea 的 State。见 Frame.themeGen。
	Theme func() *ui.Theme
}

// Frame owns window chrome, the sidebar's state and the page on show.
// Call its methods on the UI thread, once MyGo is ready.
type Frame struct {
	window  *mygo.Window
	host    host
	options SidebarOptions
	// leading belongs to a plain window's header. actions is the header's trailing
	// row, drawn the same way in both shells (see headActions). behind is the
	// whole-height request, which both shells make the same way.
	leading func()
	actions func()
	behind  bool
	// 覆盖页是一个闭包，Go 比不了它，装不进 Signal：闭包留在字段里，
	// 「换了一页」记成代号让 DynamicOn 重画子树，「现在是不是覆盖页」另存
	// 一个 bool，好让外层的 ui.Show 订阅得到——只换代号不足以叫醒它。
	pageFn  func()
	pageGen *ui.Signal[int]
	pageOn  *ui.Signal[bool]
	// 1.0 的视图只装配一轮，靠 Invalidate 重跑是旧写法：状态一律进信号，
	// 写信号就更新了读它的那一小片。
	open      *ui.Signal[bool]
	maximized *ui.Signal[bool]
	width     *ui.Signal[float32]
	title     *ui.Signal[string]
	toastGen  *ui.Signal[int]
	// themeGen 是「换了一份主题」的代号。库件在装配时就把颜色算成了常量——
	// theme.Palette() 用 ui.Untrack 读主题，明说不订阅，bodyTheme() 同理——只调
	// c.SetTheme 换不掉已经写进样式的那批值，得把子树重来一轮。走 s.Palette 的
	// token 不在此列：MyGo 在绘制时解它，换主题自己就跟上了。
	themeGen *ui.Signal[int]
}

// repaint 是「这一块该重来一轮」的代号：换页与换主题都要重装配。两个信号合成一个
// 可比较的键交给 DynamicOn，比套两层 DynamicOn 少一个动态区域，也不会让换页顺带
// 把整棵子树装两遍。
type repaint struct{ page, theme int }

// repaintKey 读那两个代号。只在 DynamicOn 的键里调，体里别读——体内不跟踪。
func (f *Frame) repaintKey() repaint {
	return repaint{page: f.pageGen.Get(), theme: f.themeGen.Get()}
}

// host 是the part of a MyGo window a Frame drives; tests supply a fake。
// 没有 Title()：窗口不广播标题的改动，改名只能走 Frame.SetTitle，
// 由 Frame 自己记住并同步头部那颗文本。
type host interface {
	Minimize()
	ToggleMaximize()
	IsMaximized() bool
	Close()
	SetTitle(string)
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
		// 最大化按钮、拖窗边都可能改状态，所以听原生回调而不是猜；
		// 按钮点完也会再问一次 IsMaximized，两边不会走岔。
		f.window.OnMaximize(func() { f.maximized.Set(true) })
		f.window.OnUnmaximize(func() { f.maximized.Set(false) })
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
	return &Frame{
		options:   o,
		actions:   o.HeaderActions,
		behind:    o.ContentBehindHeader,
		pageGen:   ui.NewSignal(0),
		pageOn:    ui.NewSignal(false),
		open:      ui.NewSignal(true),
		maximized: ui.NewSignal(false),
		width:     ui.NewSignal(float32(o.SideWidth)),
		title:     ui.NewSignal(o.Title),
		toastGen:  ui.NewSignal(0),
		themeGen:  ui.NewSignal(0),
	}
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
// The replacement is inset below the header like Content, so a page that wants
// the whole height says so with SidebarOptions.ContentBehindHeader instead of
// padding itself by Header().
func (f *Frame) SetPage(page func()) {
	f.pageFn = page
	f.pageOn.Set(page != nil)
	f.pageGen.Set(f.pageGen.Peek() + 1)
}

// SideExpanded reports the requested state, which an animation may still follow.
func (f *Frame) SideExpanded() bool { return f.open.Peek() }

// SetSideExpanded folds the sidebar to its rail, or opens it to its width.
func (f *Frame) SetSideExpanded(open bool) { f.open.Set(open) }

// SideWidth reports the chosen opened width in DIPs, ignoring clipping.
func (f *Frame) SideWidth() float32 { return f.width.Peek() }

// SetSideWidth sets that width within the configured bounds. Non-finite values
// are ignored, and this never changes the double-click default.
func (f *Frame) SetSideWidth(width float32) {
	if math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		return
	}
	f.width.Set(clampSide(f.options, width))
}

// SetTitle renames the window and the header's title together. The window does
// not tell anyone when it is renamed behind our back, so a host that renames it
// itself has to come through here as well.
func (f *Frame) SetTitle(title string) {
	f.title.Set(title)
	f.options.Title = title
	if f.host != nil {
		f.host.SetTitle(title)
	}
}

// clampSide holds a width between the option's bounds.
func clampSide(o SidebarOptions, width float32) float32 {
	width = max(float32(o.SideMinWidth), width)
	if o.SideMaxWidth > 0 {
		width = min(width, float32(o.SideMaxWidth))
	}
	return width
}

const sidebarDuration = 220 * time.Millisecond

// installTheme 把宿主给的主题装到窗口上，并在它变化时装第二次、把页面重画一轮。
// 主题的来源先做成 memo：宿主可能返回一个常量主题，直接 ui.Watch 它就会被判成「首轮
// 没读到信号、再也不会跑第二次」的静态 effect，而 memo 节点本身就是一个可订阅的来源。
//
// 推进代号要在 SetTheme 之后：重画体里那些 theme.Palette() 读的就是刚装上的这一份。
// 首轮不推——view 接下来才装配这一棵，主题已经就位，再推只会白装一遍；之后只在
// 主题内容真变了才推（逐字段比，与 theme.Apply 同一个口径），因为宿主每跑一轮 memo
// 很可能交回一个等值但新的主题对象，跟着指针推会让整棵子树白重装配。
func (f *Frame) installTheme() {
	c := ui.Current()
	theme := ui.NewMemo(f.options.Theme)
	ui.Watch(theme.Get, func(t, prev *ui.Theme) {
		if t == nil {
			return
		}
		c.SetTheme(t)
		if prev != nil && *prev != *t {
			f.themeGen.Set(f.themeGen.Peek() + 1)
		}
	})
}

// view installs the theme, then the chrome, then the toast stack.
func (f *Frame) view() {
	if f.options.Theme != nil {
		f.installTheme()
	}
	g := newChrome()
	f.build(g)
	// SetToasts 换的是整个 ToasterOptions，里头有闭包比不了，所以跟着代号重画整块。
	ui.DynamicOn(f.toastGen.Get, func(int) { drawToasts(f.options.Toasts, g) })
}

// build lays the sidebar and content out, then floats the header over them.
func (f *Frame) build(g chrome) {
	// 折叠动画跟着 open 信号走；桌面要求减少动效时 MyGo 自己会一步到位，
	// 不再需要读 Preferences 兜底。
	progress := ui.AnimateTo(func() float32 { return unit(f.open.Get()) }, ui.Animation{Duration: sidebarDuration})
	// 侧栏可见宽度是窗口尺寸与动画的乘积，做成 memo 让绑定的它能跟着走。
	shown := ui.NewMemo(func() float32 { return f.sideWidth(g.size.Get().Width, progress.Get()) })
	// MyGo paints the theme's background on the root unless told otherwise, which
	// would cover the material whole and leave the sidebar the content's colour.
	// The content column below stays opaque, so only the sidebar's strip and the
	// header let the desktop through.
	g.c.Root().Style(s.Background(func() s.Color {
		if g.mat.Get() {
			return s.Transparent
		}
		return s.Palette.Background.Alpha(1)
	}))
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip))
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
			// 换页与换主题要重建整块，但页面读到的窗口尺寸不该连带重建它，所以跟代号。
			ui.DynamicOn(f.repaintKey, func(repaint) {
				if f.pageFn != nil {
					f.pageBody(g)
					return
				}
				f.panesBody(g, shown)
			})
		})
		// The header keeps its own layer so content can run under it.
		f.header(g, shown)
		// 把手盖在侧栏边上，只在默认页、展开且动画停稳后才要：拖动中它自己会跑位。
		ui.Show(func() bool {
			return !f.pageOn.Get() && f.options.Side != nil && f.open.Get() && progress.Settled()
		}, func() { f.resizeHandle(shown) })
	})
}

// pageBody 绘制 a page that replaced the shell whole, opaque so the desktop。
// stays behind it. 覆盖页要让开浮起的头部，与两种壳的内容列同一个数（见 inset）：
// 从前要求宿主自己在页首垫 Header()，于是忘垫的占了顶部、重复垫的空出一大条。
func (f *Frame) pageBody(g chrome) {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background.Alpha(1)),
		s.PaddingTop(func() float32 { return f.inset(g.height()) }),
	).Children(func() { f.pageFn() })
}

// panesBody 绘制 the sidebar next to the content, with the divider riding on。
// their meeting point.
func (f *Frame) panesBody(g chrome, shown *ui.Memo[float32]) {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		f.side(g, shown)
		ui.Column().Key("content").Style(
			s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Overflow(s.Clip),
			s.Background(s.Palette.Background.Alpha(1)),
			// 头部浮在两栏之上，纯内容的窗口要把第一行垫到它下面。
			s.PaddingTop(func() float32 { return f.inset(g.height()) }),
		).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				if f.options.Content != nil {
					f.options.Content()
				}
			})
			// Drawn last, over the content, and relative to this column: at
			// the row's left it would mark the window's edge instead.
			ui.Show(func() bool { return f.options.Side != nil && shown.Get() > 1 }, divider)
		})
	})
}

// inset is the content's top clearance: content of any kind — a plain window's,
// a sidebar window's, a page that replaced the shell — sits below the floating
// header unless ContentBehindHeader asked for the whole height. It used to also
// ask which shell the page was in, so a sidebar window's content started at the
// window's top and every host had to remember to pad it; two pages in tpm got
// that wrong, and six tables' user-center windows padded a second time.
func (f *Frame) inset(header float32) float32 {
	if f.behind {
		return 0
	}
	return header
}

// sideWidth works out this frame's shown sidebar slice, bounded by the window.
// 读 f.width 用 Get，好让拖宽时这里跟着重算；测试在图外直接调它，Get 不订阅也不报。
func (f *Frame) sideWidth(width, progress float32) float32 {
	full := min(f.width.Get(), max(0, width-3))
	if f.options.SideMaxWidth > 0 {
		full = min(full, float32(f.options.SideMaxWidth))
	}
	rail := min(float32(f.options.SideRailWidth), full)
	return rail + (full-rail)*progress
}

// side 绘制 the sidebar column clipped to its shown width. It is gone from the。
// accessibility tree once nothing of it shows, so a folded sidebar with no rail
// stops announcing its items.
func (f *Frame) side(g chrome, shown *ui.Memo[float32]) {
	ui.Show(func() bool { return f.options.Side != nil && shown.Get() > 1 }, func() {
		ui.Column().Key("side").Style(
			s.Width(shown), s.NoShrink(true), s.Height(s.Fill), s.Overflow(s.Clip),
			// 材质在时这一栏什么都不画，桌面从侧面透进来；否则取主题的表色。
			s.Background(func() s.Color {
				if g.mat.Get() {
					return s.Transparent
				}
				return s.Palette.Surface.Alpha(1)
			}),
		).Children(func() {
			inner := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.NoShrink(true)).
				Disabled(func() bool { return shown.Get() <= 1 })
			inner.Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
					f.options.Side()
				})
				// SideToolbar 是构造时定下的字段，不是信号，这里的 if 只跑一轮也没关系。
				if f.options.SideToolbar != nil {
					// 内衬取装配轮那个值：这一栏画在 Show 的分支体里，问 chrome.space
					// 会被 Untracked 守卫报成「读一次、不跟」。
					ui.Toolbar(func() { f.options.SideToolbar() }).Style(
						s.Width(s.Fill), s.NoShrink(true), s.Padding(bodyTheme().Space(2)))
				}
			})
		})
	})
}

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}
