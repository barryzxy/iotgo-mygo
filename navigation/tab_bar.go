package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/egoist/mygo/ui"
)

// TabLook 是一条带如何标记手里那个标签。
type TabLook uint8

// 标签外观，按引擎保留它们的次序排列。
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

// 标签尺寸，按引擎保留它们的次序排列。
const (
	// TabSizeMedium 用的是条带自己的缩放。
	TabSizeMedium TabSize = iota
	TabSizeSmall
	TabSizeLarge
)

// TabOverflow 是一条带对待装不下的标签时采用的策略。
type TabOverflow uint8

// 溢出策略，按引擎保留它们的次序排列。
const (
	// TabOverflowScroll 滚动条带并加菜单。
	TabOverflowScroll TabOverflow = iota
	TabOverflowWrap
	TabOverflowNone
)

// TabItem 是一条带上的一个标签。
type TabItem struct {
	// Label 给标签命名，也就是它的无障碍名。
	Label string
	// Icon 是摆在标签文字前面的那个 kebab 图标名。
	Icon string
	// Badge 显示在标签旁。
	Badge string
	// Tooltip 是悬停时读的那句；留空就取 Label。
	Tooltip string
	// Disabled 使标签不可达。
	Disabled bool
	// NoClose 让这一个标签不带关闭按钮。
	NoClose bool
}

// TabBarOptions 调整 TabBar；零值为默认条。
type TabBarOptions struct {
	// Label 是这份标签列表的无障碍名；留空即不命名。
	Label string
	// Look 选择如何标记当前标签。
	Look TabLook
	// Placement 是条带贴着走的那条边。
	Placement TabPlacement
	// Justify 沿标签条铺开标签。
	Justify TabJustify
	// Overflow 是装不下的那些标签怎么处理。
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
	// Prefix 与 Suffix 夹在整条条带两侧。
	Prefix, Suffix func()
	// Leading 与 Trailing 夹在一个标签两侧。
	Leading, Trailing func(i int, size float32)
	// Menu 是这一个标签的上下文菜单。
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
	// Close、Add 与 More 是给操作按钮命名的文案。
	Close, Add, More string
}

// TabBar 在 *selected 上画标签，返回的 panel 就是那条带。宿主的回调直接接进引擎：
// 只跑一趟的视图在一趟之后没留下可供事后读数的结果标志，所以 onChanged/onClosed/onAdded
// 是在用户动手的那一刻就响的，从 Watch 与按钮的处理函数里面响出来。
func TabBar(selected *int, items []TabItem, o TabBarOptions) (root, panel ui.Element) {
	res := drawTabs(selected, barItems(items), barConfig(o))
	return res.root, res.list
}

// barItems 把一个条目的图标名解析到引擎自己的条目上。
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

// barConfig 把对外的这张脸翻成引擎自己的说法。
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
