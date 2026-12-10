package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/egoist/mygo/ui"
)

// TabLook 是how a bar marks the tab in hand。
type TabLook uint8

// 说明：Tab looks, in the order the engine keeps them。
const (
	// TabLookLine 为所选标签加下划线。
	TabLookLine TabLook = iota
	TabLookBar
	TabLookCard
	TabLookSegment
	TabLookHighlight
)

// TabSize 用 theme 缩放条带内边距。
type TabSize uint8

// 说明：Tab sizes, in the order the engine keeps them。
const (
	// TabSizeMedium 是the bar's own scale。
	TabSizeMedium TabSize = iota
	TabSizeSmall
	TabSizeLarge
)

// TabOverflow 是bar's policy for tabs that overflow。
type TabOverflow uint8

// 溢出 policies, in the order the 引擎 保持 them。
const (
	// TabOverflowScroll 滚动条带并加菜单。
	TabOverflowScroll TabOverflow = iota
	TabOverflowWrap
	TabOverflowNone
)

// TabItem 是one tab of a bar。
type TabItem struct {
	// Label 是 tab and is its accessible name 的文案。
	Label string
	// Icon 是kebab icon name before the label。
	Icon string
	// Badge 显示在标签旁。
	Badge string
	// Tooltip 是the hover text；Label when blank。
	Tooltip string
	// Disabled 使标签不可达。
	Disabled bool
	// NoClose leaves this 标签 无需 a Close 按钮。
	NoClose bool
}

// TabBarOptions 调整 TabBar；零值为默认条。
type TabBarOptions struct {
	// Label 是the tablist's accessible name；blank leaves it unnamed。
	Label string
	// Look 选择如何标记当前标签。
	Look TabLook
	// Placement 是the edge the bar runs along。
	Placement TabPlacement
	// Justify 沿标签条铺开标签。
	Justify TabJustify
	// Overflow 是the policy for tabs，do not fit。
	Overflow TabOverflow
	// Size 缩放内边距与字形。
	Size TabSize
	// Gap 设置标签间距；nil 时用 theme。
	Gap *float32
	// ScrollState 与调用方共享条带偏移。
	ScrollState *ui.ScrollState
	// KeepScrollbars 让溢出滚动条留在屏幕上。
	KeepScrollbars bool
	// Closable 为每个标签加关闭按钮。
	Closable bool
	// Addable 在标签后放添加按钮。
	Addable bool
	// AddDisabled 将添加按钮置灰。
	AddDisabled bool
	// NoSlide 就地绘制标记而非滑动。
	NoSlide bool
	// TabStyle 在设定外观后样式化单个标签。
	TabStyle func(tab ui.Element, index int, selected bool)
	// Layout 设定标签条根节点尺寸。
	Layout func(root ui.Element)
	// TabLayout 布局单个标签。
	TabLayout func(tab ui.Element, i int)
	// 前缀 and 后缀 flank the 整 条带。
	Prefix, Suffix func()
	// Leading and Trailing flank one 标签。
	Leading, Trailing func(i int, size float32)
	// Menu 是tab's context menu。
	Menu func(i int) func(*ui.Menu)
	// BeforeLeave 否决用户请求的切换。
	BeforeLeave func(from, to int) bool
	// Changed 在切换生效后运行一次。
	Changed func(i int)
	// Closed 在用户请求关闭标签时带上该标签。
	Closed func(i int)
	// Added 在按下添加按钮时运行。
	Added func()
	// AddMenu 非空时把添加按钮变成菜单触发器：点击弹出宿主填的菜单，不再触发 Added。
	AddMenu func(m *ui.Menu)
	// MoreExtra 在溢出菜单列完全部标签后追加宿主条目（自带分隔线），仅 Overflow 为 TabOverflowScroll 时生效。
	MoreExtra func(m *ui.Menu)
	// Close、Add 与 More 是 operation buttons 的文案。
	Close, Add, More string
}

// TabBar draws tabs over *selected; panel is the strip. 宿主 callbacks go。
// straight into the 引擎: in the run-once 视图 there is no 结果 标志 left to。
// 读取 after the 趟, so onChanged/onClosed/onAdded fire the 时刻 the 用户。
// 说明：acts, from inside the Watch and the button handlers。
func TabBar(selected *int, items []TabItem, o TabBarOptions) (root, panel ui.Element) {
	res := drawTabs(selected, barItems(items), barConfig(o))
	return res.root, res.list
}

// barItems 解析an item's icon name onto the engine's item。
func barItems(items []TabItem) []tabItem {
	out := make([]tabItem, len(items))
	for i, item := range items {
		out[i] = tabItem{Label: item.Label, Badge: item.Badge, Tooltip: item.Tooltip,
			Disabled: item.Disabled, NoClose: item.NoClose}
		if item.Icon != "" {
			out[i].Icon = icon.Must(item.Icon)
		}
	}
	return out
}

// barConfig 映射the exported face onto the engine's own words。
func barConfig(o TabBarOptions) tabsConfig {
	return tabsConfig{
		label: o.Label, look: tabLook(o.Look), axis: barAxis(o.Placement, axisTop),
		just: barJustify(o.Justify, justifyStart),
		flow: tabFlow(o.Overflow), size: tabSize(o.Size), gap: o.Gap, scroll: o.ScrollState,
		keepBars: o.KeepScrollbars, closable: o.Closable, addable: o.Addable, addDisabled: o.AddDisabled,
		noSlide: o.NoSlide, tabStyle: o.TabStyle, layout: o.Layout, tabLayout: o.TabLayout,
		prefix: o.Prefix, suffix: o.Suffix, leading: o.Leading, trailing: o.Trailing,
		menu: o.Menu, beforeLeave: o.BeforeLeave, words: tabWords{Close: o.Close, Add: o.Add, More: o.More},
		onChanged: o.Changed, onClosed: o.Closed, onAdded: o.Added,
		addMenu: o.AddMenu, moreExtra: o.MoreExtra,
	}
}
