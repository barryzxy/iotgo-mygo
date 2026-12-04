package tabsx

import (
	"cmp"
	"fmt"

	"github.com/egoist/mygo/ui"
)

// Type 只选择外观，不改变输入、焦点与无障碍行为。
type Type uint8

const (
	Line Type = iota
	Bar
	Card
	Segment
	Highlight
)

// Size 使用主题间距缩放，避免在高 DPI 下固定像素尺寸。
type Size uint8

const (
	Medium Size = iota
	Small
	Large
)

// Placement 决定页签轴向及指示条位置，内容面板由宿主布局。
type Placement uint8

const (
	Top Placement = iota
	Bottom
	Left
	Right
)

// Justify 对齐页签；Fill 为零基准等分，可被 TabLayout 覆盖。
type Justify uint8

const (
	Start Justify = iota
	Center
	End
	SpaceBetween
	SpaceAround
	SpaceEvenly
	Fill
)

// Overflow 的三种策略互斥，Wrap 不同时滚动。
type Overflow uint8

const (
	Scroll Overflow = iota
	Wrap
	None
)

// Item 不绑定图标库；Icon 可由应用传入任意来源的 SVG。
type Item struct {
	Label    string
	Icon     *ui.SVG
	Badge    string
	Tooltip  string
	Disabled bool
	NoClose  bool
}

// Words 由宿主传入译文；关闭按钮的无障碍名为 Close + ": " + Item.Label。
type Words struct{ Close, Add, More string }

// Options 只保存数据与构建函数，不保存构建轮内的元素。
// Layout/TabLayout 在默认配置之后、子内容之前执行，只配置布局。
// Prefix/Suffix 属于整条页签栏，Leading/Trailing 属于单个页签。
// TabStyle 在默认外观之后同步配置视觉，不创建子元素、不改布局或选中值、不保存元素。
// ScrollState 为 nil 时使用内部状态；非 nil 时与宿主滚动操作共用状态。
// KeepScrollbars 保留溢出时的常驻滚动条，宽度和颜色继承主题。
// BeforeLeave 是同步判定，只处理用户切换，不拦截宿主主动设置 selected。
type Options struct {
	Type                                    Type
	Size                                    Size
	Placement                               Placement
	Justify                                 Justify
	Overflow                                Overflow
	Gap                                     *float32
	ScrollState                             *ui.ScrollState
	KeepScrollbars                          bool
	TabStyle                                func(tab ui.Element, index int, selected bool)
	Layout                                  func(root ui.Element)
	TabLayout                               func(tab ui.Element, i int)
	Closable, Addable, AddDisabled, NoSlide bool
	Prefix, Suffix                          func(c *ui.Context)
	Leading, Trailing                       func(c *ui.Context, i int, size float32)
	Menu                                    func(i int) func(m *ui.Menu)
	BeforeLeave                             func(from, to int) bool
	Words                                   Words
}

// Result 的元素只能在当前构建轮使用；增删事件在返回后处理，避免修改正在遍历的切片。
type Result struct {
	Root, List ui.Element
	Changed    bool
	Closed     int // -1 表示没有关闭请求。
	Added      bool
}

// state 只保存跨帧数据与句柄，绝不保存 ui.Element 或组件 Parts。
type state struct {
	shadow       int
	menuOpen     bool
	scroll       ui.ScrollState
	lastSelected int
	lastCount    int
	lastViewport ui.Rect
	lastContent  ui.Rect
	lastAxis     Placement
	warm         bool
}

// Tabs 使用 TabsBase 处理输入，用影子下标隔离尚未获准的切换。
// 调用前使用 c.Key；零项时 selected 为 -1，重新添加后自动归一到有效范围。
func Tabs(c *ui.Context, selected *int, items []Item, o Options) Result {
	if selected == nil {
		panic("tabsx: selected must not be nil")
	}
	o.Words.Close = cmp.Or(o.Words.Close, "Close tab")
	o.Words.Add = cmp.Or(o.Words.Add, "Add tab")
	o.Words.More = cmp.Or(o.Words.More, "More tabs")
	*selected = clampIndex(*selected, len(items))
	before := *selected
	root := ui.Row(c).Shrink(0).MinWidth(0).MinHeight(0).AlignItems(ui.Center)
	if o.vertical() {
		root.Column()
	}
	root.Gap(c.Theme().Space(1))
	if o.Layout != nil {
		o.Layout(root)
	}
	s := ui.Local(root, "tabsx-state", func() state {
		return state{lastSelected: -1, lastCount: -1}
	})
	s.shadow = before
	result := Result{Root: root, Closed: -1}
	var view ui.Element
	tabs := make([]ui.Element, len(items))
	root.Children(func() {
		buildSlot(c, "prefix", o.Prefix)
		view = viewport(c, s, o)
		view.Children(func() {
			parts := ui.TabsBase(c.Key("list"), &s.shadow, len(items))
			result.List = parts.List
			configureList(c, parts.List, view.LayoutBounds(), o)
			parts.List.Children(func() {
				for i, item := range items {
					c.Key(i)
					tab := parts.Tab(i).Label(item.Label).Disabled(item.Disabled)
					tabs[i] = tab
					configureTab(c, tab, i, o)
					if o.Menu != nil {
						tab.ContextMenu(o.Menu(i))
					}
					tab.Tooltip(cmp.Or(item.Tooltip, item.Label))
					var closeSlot ui.Element
					tab.Children(func() {
						buildContent(c, item, i, o)
						if o.Closable && !item.NoClose {
							size := operationSize(c, o)
							closeSlot = ui.Box(c.Key("close-slot")).Size(size, size).Shrink(0)
						}
					})
					if o.Closable && !item.NoClose {
						// RoleTab 是无障碍叶节点，实际按钮必须作为同级节点，不能藏在页签内。
						button := ui.ButtonBase(c.Key(fmt.Sprintf("close-%d", i))).Disabled(item.Disabled)
						operation(c, button, closeSymbol, o.Words.Close+": "+item.Label, o)
						placeClose(c, button, closeSlot, parts.List)
						if button.Clicked() {
							result.Closed = i
						}
					}
					if o.Closable && !item.NoClose && !item.Disabled && tab.Focused() && tab.Shortcut(0, ui.KeyDelete) {
						result.Closed = i
					}
				}
			})
			reserveOverflow(c, parts.List, tabs, o)
		})
		if o.Addable {
			button := ui.ButtonBase(c.Key("add")).Disabled(o.AddDisabled)
			operation(c, button, addSymbol, o.Words.Add, o)
			result.Added = button.Clicked()
		}
		if o.Overflow == Scroll && overflowing(s, o) {
			buildMore(c, s, items, o)
		} else {
			s.menuOpen = false
		}
		if o.compactAdd() && o.Suffix != nil {
			ui.Spacer(c.Key("after-actions")).MinWidth(0).MinHeight(0)
		}
		buildSlot(c, "suffix", o.Suffix)
	})
	if result.Closed >= 0 {
		// 关闭始终独立于选择，哪怕底层复合输入同时报告了父页签点击。
		s.shadow = before
	}
	if s.shadow != before && s.shadow >= 0 && s.shadow < len(items) && !items[s.shadow].Disabled {
		if o.BeforeLeave == nil || o.BeforeLeave(before, s.shadow) {
			*selected = s.shadow
			result.Changed = true
		} else if before >= 0 {
			// 拒绝键盘切换时也把焦点交还原页签，避免下一次箭头从被拒绝项开始。
			tabs[before].Focus()
		}
		c.Invalidate()
	}
	s.shadow = *selected
	for i, tab := range tabs {
		tab.Checked(i == *selected)
		paintTab(c, tab, i == *selected, o)
		if o.TabStyle != nil {
			o.TabStyle(tab, i, i == *selected)
		}
	}
	if *selected >= 0 {
		paintIndicator(c, result.List, tabs[*selected], o)
	}
	updateViewport(c, s, view, result.List, tabs, *selected, o)
	return result
}

// clampIndex 给空列表保留明确的未选中值，删除末项也不会留下越界下标。
func clampIndex(i, n int) int {
	if n == 0 {
		return -1
	}
	return max(0, min(i, n-1))
}

// vertical 统一轴向判断，避免四向放置只改变外观却忘了滚动轴。
func (o Options) vertical() bool { return o.Placement == Left || o.Placement == Right }

// compactAdd 让自然尺寸页签后的新增按钮紧随内容，不吃掉两者之间的剩余空间。
// 等分、自定义伸缩、对齐及换行仍使用完整可见区，不能改变这些模式的布局基准。
func (o Options) compactAdd() bool {
	return o.Addable && o.Justify == Start && o.TabLayout == nil && o.Overflow != Wrap
}

// buildSlot 使用独立稳定身份，某个插槽消失不会移动另一插槽的输入状态。
func buildSlot(c *ui.Context, key string, build func(*ui.Context)) {
	if build == nil {
		return
	}
	ui.Row(c.Key(key)).Shrink(0).AlignSelf(ui.Center).Gap(c.Theme().Space(1)).Children(func() { build(c) })
}

// configureList 将主轴约束与内容尺寸分开，滚动列表也可以等分可见宽度。
func configureList(c *ui.Context, list ui.Element, room ui.Rect, o Options) {
	gap := c.Theme().Space(1)
	if o.Gap != nil {
		gap = max(0, *o.Gap)
	}
	list.Gap(gap).AlignItems(ui.Stretch).MinWidth(0).MinHeight(0)
	if o.vertical() {
		list.Column().FocusGroup(ui.Vertical).FillWidth()
		if o.Justify == Fill || o.TabLayout != nil || o.Overflow == Wrap {
			list.HeightPercent(100)
		} else if !o.compactAdd() {
			list.MinHeightPercent(100)
		}
	} else {
		if o.Justify == Fill || o.TabLayout != nil || o.Overflow == Wrap {
			list.WidthPercent(100)
		} else if !o.compactAdd() {
			list.MinWidthPercent(100)
		}
	}
	// 滚动轴对子元素按无界尺寸测量，百分比不能约束 Flex；使用已提交的可见区尺寸。
	if o.Overflow == Scroll && !o.compactAdd() {
		if o.vertical() && room.H > 0 {
			if o.Justify == Fill || o.TabLayout != nil {
				list.Height(room.H)
			} else {
				list.MinHeight(room.H)
			}
		} else if !o.vertical() && room.W > 0 {
			if o.Justify == Fill || o.TabLayout != nil {
				list.Width(room.W)
			} else {
				list.MinWidth(room.W)
			}
		}
	}
	align := []ui.Align{ui.Start, ui.Center, ui.End, ui.SpaceBetween, ui.SpaceAround, ui.SpaceEvenly}
	if int(o.Justify) < len(align) {
		list.Justify(align[o.Justify])
	}
	if o.Overflow == Wrap {
		list.Wrap()
	}
	if o.Type == Segment {
		list.Padding(c.Theme().Space(.5)).Radius(c.Theme().Radius).Background(c.Theme().Text.Alpha(.06))
	}
}

// configureTab 先设预设再让调用方覆写 Flex，且不收缩页签内部的操作按钮。
func configureTab(c *ui.Context, tab ui.Element, i int, o Options) {
	t := c.Theme()
	scale := o.scale()
	tab.Padding(t.Space(1.5)*scale, t.Space(3)*scale).Gap(t.Space(1.5)).Radius(t.Radius).
		Shrink(0).AlignItems(ui.Center).Justify(ui.Center)
	if o.Justify == Fill {
		tab.Grow(1).Basis(0).Shrink(1).MinWidth(0).MinHeight(0)
	}
	if o.TabLayout != nil {
		o.TabLayout(tab, i)
	}
}

// buildContent 只通过 MyGo 绘制数据；可收缩文字不挤掉图标和关闭按钮。
func buildContent(c *ui.Context, item Item, i int, o Options) {
	size := c.Theme().Space(3.5) * o.scale()
	if o.Leading != nil {
		ui.Row(c.Key("leading")).Shrink(0).Children(func() { o.Leading(c, i, size) })
	} else if item.Icon != nil {
		ui.Icon(c.Key("icon"), item.Icon).Size(size, size).Shrink(0)
	}
	text := ui.Text(c.Key("label"), item.Label).FontSize(size).SingleLine()
	if o.Justify == Fill || o.TabLayout != nil {
		text.Grow(1).MinWidth(0)
	} else {
		text.Shrink(0)
	}
	if o.Trailing != nil {
		ui.Row(c.Key("trailing")).Shrink(0).Children(func() { o.Trailing(c, i, size) })
	} else if item.Badge != "" {
		ui.Text(c.Key("badge"), item.Badge).Shrink(0).FontSize(size*.85).
			Padding(0, c.Theme().Space(1)).Radius(c.Theme().Radius).Background(c.Theme().Text.Alpha(.08))
	}
}

// buildMore 使用原生菜单骨架保持键盘导航和禁用语义，选择仍经过统一的切换拦截。
func buildMore(c *ui.Context, s *state, items []Item, o Options) {
	m := ui.MenuBase(c.Key("more"), &s.menuOpen)
	operation(c, m.Trigger, moreSymbol, o.Words.More, o)
	m.Popup(func(panel ui.Element) {
		t := c.Theme()
		panel.Padding(t.Space(1)).Radius(t.Radius).Background(t.Surface).Border(1, t.Border)
		ui.Scroll(c.Key("menu-scroll")).MaxHeight(320).MinWidth(160).Children(func() {
			for i, item := range items {
				c.Key(i)
				entry := m.CheckItem(s.shadow == i).Disabled(item.Disabled).Label(fmt.Sprintf("%s: %s", o.Words.More, item.Label)).
					Padding(t.Space(1.5), t.Space(2)).Radius(t.Radius)
				if entry.Highlighted() {
					entry.Background(t.Text.Alpha(.08))
				}
				entry.Children(func() {
					mark := ""
					if s.shadow == i {
						mark = "✓"
					}
					ui.Text(c, mark).Width(t.Space(4)).Shrink(0)
					ui.Text(c, item.Label).SingleLine()
				})
				if entry.Clicked() && !item.Disabled {
					s.shadow = i
				}
			}
		})
	})
}
