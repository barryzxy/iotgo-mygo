package shell

import (
	"runtime"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Header is the floating header's height in DIPs for this frame, clearing
// native window controls and the theme's font size. Content builders pad
// themselves by it; the header itself stays above content for window dragging.
//
// 它是一次性读数，故用 Peek 而不是 Get：宿主拿它去算一个 padding，1.0 的视图
// 只装配一轮，在体内订阅一个没人跟的读者只会让 Untracked 守卫报红。要让头部
// 高度跟随标题栏，得把它写成绑定，见 chrome.height。
func Header() float32 {
	bar := ui.Current().TitleBar()
	return max(48, bar.Peek().Height, bodyTheme().Rem(3))
}

// bodyTheme 是装配轮取一次的主题。视图体内直接 c.Theme() 读的是个快照，1.0 会把
// 这种「读了不会跟」的窗口值报成 untracked；包一层 Untrack 是明说「我只要现在这个
// 值」，Header、CaptionRoom 与 toast 的内衬都这么问。要跟着主题变的写法是把它放进
// 绑定或 memo，见 chrome.space。
//
// 它跟的是「装配轮」而不是主题信号：在 shell 的页面与头部里用它没问题，那两块在
// 换主题时会被重画一轮（见 Frame.themeGen）；画在那之外的宿主内容要自己把换主题
// 记成一个代号，否则这一读就永远停在开窗那一份。
func bodyTheme() *ui.Theme { return ui.Untrack(func() *ui.Theme { return ui.Current().Theme() }) }

// Gutter is the shell's one left inset: the room a page leaves between itself
// and the window's edge. The header lines its title up with the same number,
// so the page's first row and the title above it stand on one margin. A frame
// that pads its pages differently says so with SidebarOptions.ContentGutter.
func Gutter() float32 { return 16 }

// chrome 收着外壳要向窗口问的三件事：原生标题栏让出的边、窗口尺寸、有没有材质。
// 1.0 里它们都是 ui.Reader，只能在绑定里 Get——装配轮抓一次就成了过期快照。
// c 是装配轮的上下文，绑定期（样式求解那趟）照样能用，本库到处这么写。
type chrome struct {
	c    *ui.Context
	bar  ui.Reader[ui.TitleBar]
	size ui.Reader[ui.Size]
	mat  ui.Reader[bool]
}

// newChrome 取好这三个 reader，必须在视图里调用。
func newChrome() chrome {
	c := ui.Current()
	return chrome{c: c, bar: c.TitleBar(), size: c.Size(), mat: c.Vibrancy()}
}

// height 是浮动头部的高度：不低于 48，也要容得下原生按钮与主题字号。
// 只在绑定里调，标题栏与字号的变动才带得动它。
func (g chrome) height() float32 {
	return max(48, g.bar.Get().Height, g.c.Theme().Rem(3))
}

// lead 是头部左边要让开的宽度：mac 的红黄绿在左边，位置由标题栏报。
func (g chrome) lead() float32 {
	left := g.bar.Get().Left
	inset := max(8, left)
	if runtime.GOOS == "darwin" && left > 0 {
		inset += 16
	}
	return inset
}

// trail 是头部右侧要避让的宽度，Windows 上还要加上自绘的三颗窗口按钮。
func (g chrome) trail() float32 {
	right := max(8, g.bar.Get().Right)
	if runtime.GOOS == "windows" {
		right += captionWidth(g.c.Theme())
	}
	return right
}

// space 是主题间距，写成绑定好让字号变化时一起挪：只给 memo/绑定用（如 header
// 的 gap）。装配期的样式链上别问它——那里的读不会跟，1.0 会报成 untracked；
// 一次性读数走 bodyTheme()。
func (g chrome) space(n float32) float32 { return g.c.Theme().Space(n) }

// headerRow 把头部那一行画出来：绝对定位浮在两栏之上，兼作拖窗区。
// shown 是侧栏当前可见宽度，room/inset 都从它推出来，三处共用一次计算。
func (f *Frame) header(g chrome, shown *ui.Memo[float32]) {
	height := ui.NewMemo(g.height)
	left := ui.NewMemo(g.lead)
	gap := ui.NewMemo(func() float32 { return g.space(1) })
	// 侧栏头能占的宽度：可见宽度扣掉头部的左衬与一格间隙。
	room := ui.NewMemo(func() float32 { return max(0, shown.Get()-left.Get()-8) })
	// 标题的左衬：content-title 这行从侧栏头结束处起，gutter 那截要补回来，
	// 页面第一行和它上面的标题才站在同一条边线上（见 TestHeaderTitleSitsOnTheGutter）。
	inset := ui.NewMemo(func() float32 {
		gutter := float32(f.options.ContentGutter)
		if gutter <= 0 {
			gutter = Gutter()
		}
		return max(8, shown.Get()+gutter-left.Get()-room.Get()-gap.Get())
	})
	ui.Row().Key("header").Style(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
		s.Height(height), s.Align(s.Center), s.Gap(gap),
		s.Padding(6), s.PaddingLeft(left), s.PaddingRight(g.trail),
	).DragWindow().Children(func() {
		// 换页与换主题要重画头部（宿主在这一带里也是装配时算颜色），但头部读的那些
		// 尺寸不该连带重画它，所以跟代号而非跟值。
		ui.DynamicOn(f.repaintKey, func(repaint) {
			if f.pageFn != nil {
				return
			}
			if f.options.Side == nil {
				f.plainHead()
				return
			}
			f.sideHead(g, room, gap)
			ui.Row().Key("content-title").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Overflow(s.Clip),
				s.Padding(0, 8, 0), s.PaddingLeft(inset)).Children(func() {
				if f.options.ContentTitle != nil {
					f.options.ContentTitle()
				}
			})
			// 标题那行吃满剩下的宽度，所以尾部这一行天然落在它右端、自绘标题栏
			// 按钮让出的那条边线之内——与普通窗口共用一个画法（见 headActions）。
			f.headActions()
		})
	})
	if runtime.GOOS == "windows" {
		f.captionButtons(g, height)
	}
}

// plainHead 是a plain window's header: its own leading, or the window title。
func (f *Frame) plainHead() {
	// leading/actions 是构造时定下的字段，不是信号，这里的 if 只跑一轮也没关系。
	if f.leading != nil {
		ui.Row().Key("head-leading").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), s.Overflow(s.Clip)).
			Children(func() { f.leading() })
	} else {
		f.windowTitle()
	}
	f.headActions()
}

// headActions 是头部尾部那一行的唯一画法：两种窗口共用，免得普通窗口与带侧栏
// 的窗口各写一份间距与收缩，改一档就分叉。
func (f *Frame) headActions() {
	if f.actions == nil {
		return
	}
	// 这一行画在 DynamicOn 体内，间距得取装配轮那个值（bodyTheme），
	// 问 chrome.space 会被 Untracked 守卫报成「读一次、不跟」。
	ui.Row().Key("head-actions").Style(s.NoShrink(true), s.Gap(bodyTheme().Space(1))).Children(func() { f.actions() })
}

// windowTitle names the window, following a later Frame.SetTitle call.
func (f *Frame) windowTitle() {
	ui.Show(func() bool { return f.title.Get() != "" }, func() {
		ui.Row().Key("head-title").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), s.Overflow(s.Clip)).
			Children(func() {
				ui.Text(f.title).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.Ellipsis("…"))
			})
	}, func() { ui.Spacer() })
}

// sideHead keeps the sidebar's own head inside the header, clipped to its room.
func (f *Frame) sideHead(g chrome, room, gap *ui.Memo[float32]) {
	toggle := f.options.ShowToggle && f.options.Side != nil
	ui.Row().Key("side-head").Style(s.Width(room), s.NoShrink(true), s.Height(s.Fill), s.Align(s.Center), s.Gap(gap), s.Overflow(s.Clip)).
		Children(func() {
			if toggle {
				label := f.options.ToggleLabel
				if label == "" {
					label = "Toggle sidebar"
				}
				// One button holds the panel both ways, so it sounds like a flip.
				kit.Click(f.toggleButton(g, label), sound.Toggle, func() {
					f.SetSideExpanded(!f.open.Peek())
				})
			}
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
func (f *Frame) toggleButton(g chrome, label string) ui.Element {
	closed, open := icon.Must("panel-left-close"), icon.Must("panel-left-open")
	// 边长与圆角做成 memo 而不是就地读主题：这颗按钮画在 DynamicOn 的体内，
	// 那里不跟踪读数，直接 c.Theme() 会被 Untracked 守卫报红，而它两个数本来
	// 就该跟着字号变。
	square := ui.NewMemo(func() float32 { return max(28, g.c.Theme().Rem(2)) })
	corner := ui.NewMemo(func() float32 { return g.c.Theme().Radius })
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(
		s.Width(square), s.Height(square), s.Align(s.Center), s.Justify(s.Center), s.Radius(corner),
		// 悬停底色走 s.Hover：交互态是属性，不再每帧轮询 Hovered()。
		s.Background(s.Palette.SurfaceHover.Alpha(0)),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})))
	// 图标跟着开合状态换：折叠时给「展开」那个，反之亦然。
	b.Children(func() {
		ui.Icon(func() *ui.SVG {
			if f.open.Get() {
				return closed
			}
			return open
		}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
	})
	return b
}

// leadInset clears the native window controls at the header's start. 和 Header
// 一样是一次性读数，供宿主在自己页面里避让原生按钮用。
func leadInset() float32 {
	c := ui.Current()
	left := c.TitleBar().Peek().Left
	inset := max(8, left)
	if runtime.GOOS == "darwin" && left > 0 {
		inset += 16
	}
	return inset
}
