package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TriPaneOptions dress a TriPane. Center is the one slot that cannot be left
// out; every other pane and strip is simply not drawn when it is not given.
type TriPaneOptions struct {
	// Left, Center and Right are the three panes' bodies. Left is drawn only
	// while LeftOpen, Right only while RightOpen; Center is always there.
	Left, Center, Right func()
	// LeftRail and RightRail are icon strips pinned to the window's edges,
	// drawn whether their pane is open or folded away, so a folded pane still
	// has the button that brings it back. Nil means no strip on that side.
	LeftRail, RightRail func()
	// RailWidth is a strip's width in DIPs; 0 reads as 40.
	RailWidth float32
	// LeftSize is the left pane's width in DIPs, written back by its handle.
	// CenterSize is the middle's width, written back by the handle between the
	// middle and the right column; the right column takes what is left, so it
	// is the pane that follows the window's own resizing. A CenterSize that
	// starts at 0 or less is seeded on assembly: the room the window offers,
	// less the strips, the open left pane and RightDefault. While the right
	// panel is folded and a RightRail is given, the middle instead takes what
	// the strip leaves - a strip is a fixed-width column, so it cannot absorb
	// the room a handle moved, and pinning the middle to a DIP number would
	// only leave it stale behind the next drag.
	LeftSize, CenterSize *float32
	// LeftOpen and RightOpen say whether the two side panes show. Folding the
	// left pane takes its handle with it; the right one, while a RightRail is
	// given, keeps its split with the handle pinned, so what the middle holds
	// is not rebuilt when the panel comes and goes. Set *CenterSize back to 0
	// when a folded right panel is opened again, so its width is seeded afresh
	// from RightDefault rather than left at the strip's width.
	LeftOpen, RightOpen bool
	// RightDefault is the right column's wanted width when CenterSize has
	// never been dragged, used to seed the middle; 0 reads as 320.
	RightDefault float32
	// LeftMin, CenterMin and RightMin are the floors a drag cannot cross, in
	// DIPs; 0 reads as 200, 320 and 200. RightMin measures the right pane's
	// body, the strip beside it not counted.
	LeftMin, CenterMin, RightMin float32
	// OnChange runs after either handle moved, once per moving - the place to
	// write the widths down.
	OnChange func()
}

// TriPane lays out three columns side by side - aside, page and tool column -
// with a draggable handle between the left and the middle and another between
// the middle and the right. Each side column can carry an icon strip at the
// window's edge and can be folded away whole. The bones are two of the
// kernel's ui.Split, the same one SplitPane is dressed from, so the handles
// warm, tab and take the arrows the way every split in the library does.
func TriPane(o TriPaneOptions) ui.Element {
	c := ui.Current()
	if o.Center == nil {
		panic("layout: TriPane needs Center")
	}
	if o.LeftOpen && (o.Left == nil || o.LeftSize == nil) {
		panic("layout: TriPane needs Left and LeftSize while LeftOpen")
	}
	if o.RightOpen && (o.Right == nil || o.CenterSize == nil) {
		panic("layout: TriPane needs Right and CenterSize while RightOpen")
	}
	railW := o.RailWidth
	if railW <= 0 {
		railW = 40
	}
	leftMin, centerMin, rightMin := o.LeftMin, o.CenterMin, o.RightMin
	if leftMin <= 0 {
		leftMin = 200
	}
	if centerMin <= 0 {
		centerMin = 320
	}
	if rightMin <= 0 {
		rightMin = 200
	}
	if o.RightOpen && *o.CenterSize <= 0 {
		// 首次装配：中栏初始宽 = 窗口宽 − 两侧工具条 − 开着的左栏 − 右栏期望宽。
		// Peek：只读这一回，窗口 Resize 后右栏自然吃掉差值（它是拿剩余的那格）。
		// 宽度还没报上来（首帧）时这一轮不播种，留给下一帧，免得把 0 宽窗口
		// 算出的下限钉成终值。
		if width := c.Size().Peek().Width; width > 0 {
			rightWant := o.RightDefault
			if rightWant <= 0 {
				rightWant = 320
			}
			room := width - rightWant
			if o.LeftRail != nil {
				room -= railW
			}
			if o.RightRail != nil {
				room -= railW
			}
			if o.LeftOpen {
				room -= *o.LeftSize
			}
			if room < centerMin {
				room = centerMin
			}
			*o.CenterSize = room
		}
	}

	strip := func(body func()) ui.Element {
		return ui.Column().Style(s.Width(railW), s.NoShrink(true), s.Height(s.Fill)).Children(body)
	}
	// centerRight 是中栏加右栏那一对。有右工具条时，中栏与右格之间的分割
	// 常挂：面板的开合只发生在分割的第二格内部（合上时第二格只剩工具条，
	// 手柄用 Limits 钉死），中栏里页签条这类件的焦点路径才不会跟着开合
	// 一起变——内核按子元素下标记焦点，结构一变焦点就丢。作为左分割的
	// 第二格时它自己得是一整根 Row——分割的 pane 是一只竖排的盒，多个
	// 子件会被竖着叠起来。
	centerRight := func() {
		if o.RightRail == nil && !o.RightOpen {
			o.Center()
			return
		}
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			secondMin := rightMin
			if o.RightRail != nil {
				secondMin += railW
			}
			second := func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(o.Right)
					if o.RightRail != nil {
						strip(o.RightRail)
					}
				})
			}
			if o.RightRail != nil && !o.RightOpen {
				secondMin = railW
				second = func() { strip(o.RightRail) }
			}
			// 面板合着时手柄量的必须是工具条那一格（Second），而不是中栏。中栏的宽
			// 是装配那一刻按窗口宽扣掉左栏钉下的一个 DIP 数，左柄一拖它就过期：中栏
			// 抱着旧宽度不动，多出来（或不够）的那一段全落进第二格，而工具条是定宽、
			// NoShrink 的件，只贴在那一格的头里——于是条和窗口缘之间空出一条带，操作
			// 员看到的就是「拖左栏，工具条不跟着走」。量第二格则中栏拿剩余：左柄拖到
			// 哪一步，条都贴住窗口缘，页面自己变宽变窄。
			size, railOnly := o.CenterSize, railW
			folded := o.RightRail != nil && !o.RightOpen
			if folded {
				size = &railOnly
			}
			split := SplitPane(size, o.Center, second)
			limits := ui.SplitLimits{FirstMin: centerMin, SecondMin: secondMin}
			if folded {
				// 内核会把 limits 跟着 Second 换轴（它按「尺寸量那一格」排 First），所以
				// 这里按物理位置写：条那一格钉死在 railW（下限等于上限，拖不动），中栏
				// 的地板交给 centerMin。视觉上仍是原来那条 1 DIP 的线。
				limits = ui.SplitLimits{FirstMin: centerMin, SecondMin: railW, SecondMax: railW}
				split.Second()
			}
			split.Limits(limits).Key("tripane-center-split")
			split.Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill))
			if o.OnChange != nil {
				split.OnChange(o.OnChange)
			}
		})
	}
	// 高度得自己报：内核不把子件沿交叉轴拉满（实测 Row(Height Fill) 里一颗裸 Row
	// 只拿到内容高并被竖着居中），所以 Grow(1) 只在纵列的父级里管用——把它放进一根
	// Row（tmaitools.Page 的 root 便是）时，三栏会塌成中间一条。补上 Height(Fill)
	// 两轴都有了着落，而纵列里它与 Grow(1) 并存，不会盖掉兄弟件占的那几 DIP。
	return ui.Row().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(s.Fill), s.Align(s.Stretch), s.Overflow(s.Clip)).Children(func() {
		if o.LeftRail != nil {
			strip(o.LeftRail)
			VDivider()
		}
		if !o.LeftOpen {
			centerRight()
			return
		}
		split := SplitPane(o.LeftSize, o.Left, centerRight)
		split.Limits(ui.SplitLimits{FirstMin: leftMin, SecondMin: centerMin}).Key("tripane-left-split")
		split.Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill))
		if o.OnChange != nil {
			split.OnChange(o.OnChange)
		}
	})
}
