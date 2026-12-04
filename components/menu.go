package components

// menu.go 是菜单：条目用声明式的切片写，面板与按键交给 MyGo。
//
// 不自绘菜单行。ui.Menu 那套（Up/Down/Home/End、首字母跳转、子菜单左右键、
// Escape 逐层关闭、焦点进出与归还、读屏看到的 menu/checkbox/radio 角色，以及
// Subtitle、Trailing、Shortcut、Checked、Danger）在窗口内按主题绘制，而本库的
// theme.Apply 每帧装的就是那份主题——自己画一行等于把这些全部重做一遍。
// 这里只做原生给不了的三件事：
//  1. 把 []MenuItemSpec 摊成 m.Item(...) 的调用，并把「隐藏的项不该留下多余
//     分隔线」这条规则收敛成纯函数 PlanMenu；
//  2. 把 *ui.SVG 缓存成 ui.MenuIcon（原生明确要求做一次，别在 build 里做）；
//  3. 触发件用本库的 Button 画，尺寸与档位跟工具条里其他按钮一致。

import (
	"cmp"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
	"github.com/barryzxy/iotgo-mygo/theme"
)

// MenuItemSpec 声明一个菜单项。至少要给 Label：Label 是读屏听到的名字，
// 也是键入首字母跳转的目标，不能只靠图标。
type MenuItemSpec struct {
	// ID 是回传给宿主的标识；空时用 Label。ID 稳定，Label 就可以随翻译与
	// 状态变化（「暂停」↔「继续」）而不丢选择。
	ID string
	// Label 是项上显示的文字。
	Label string
	// Subtitle 是第二行的小字（用一句话说明这一项会动哪些设备）。
	Subtitle string
	// Trailing 是行尾的短文字（文件大小、条数），画在快捷键前面。
	Trailing string
	// Tooltip 在指针停住时显示；禁用项靠它说明为什么不能点。
	Tooltip string
	// Icon 是行首图标。菜单要求模板图（颜色随行文字色），这里已经按模板
	// 转换并缓存，见 MenuIcon。
	Icon *ui.SVG
	// Section 是分组名：相邻可见项的 Section 不同处分隔线。空串是一组。
	Section string
	// Checked 画对勾，用于「这一项切换一个开关」。
	Checked bool
	// Radio 画圆点，用于一组互斥选择（排序方式、波特率）。
	Radio bool
	// Danger 用危险色画文字与图标；颜色不说给读屏听，Label 仍要写清做什么。
	Danger bool
	// Disabled 灰掉且选不中，Tooltip 照旧显示。
	Disabled bool
	// Hidden 根本不画出来（按权限、按当前状态出现的项）。整段隐藏时它
	// 所属的分隔线也不会出现，见 PlanMenu。
	Hidden bool
	// Shortcut 与 Mods 在行尾显示这个组合键；视图自己处理按键，
	// 这里只负责把提示画出来（见 Context.Shortcut / Hotkey）。
	Shortcut ui.Key
	Mods     ui.Modifiers
	// Submenu 是点开后再展开的一层，规则与外层相同（可继续嵌套）。
	Submenu []MenuItemSpec
}

// MenuRow 是 PlanMenu 排好的一行：Separator 为真时是分隔线，否则是一个项。
type MenuRow struct {
	Separator bool
	Item      MenuItemSpec
}

// PlanMenu 丢掉 Hidden 的项，并按 Section 的变化插入分隔线。
//
// 之所以先过滤再分组：分隔线属于「看得见的两项之间」，若按原顺序判断，
// 一项被隐藏就会在它的位置留下空线，菜单首尾也可能多出孤线。
func PlanMenu(items []MenuItemSpec) []MenuRow {
	rows := make([]MenuRow, 0, len(items))
	for _, it := range items {
		if it.Hidden {
			continue
		}
		// 只看已经画出来的最后一项属于哪一组：整组被隐藏时不会误插分隔线。
		if n := len(rows); n > 0 && !rows[n-1].Separator && rows[n-1].Item.Section != it.Section {
			rows = append(rows, MenuRow{Separator: true})
		}
		rows = append(rows, MenuRow{Item: it})
	}
	return rows
}

// BuildMenu 把声明式条目画进 m，返回本轮被选中项的 ID（没人被选则 ""）。
//
// 交给任何以 func(m *ui.Menu) 为参数的原生入口都行：el.ContextMenu（系统的
// 菜单）、el.PopoverMenu（右键，窗口内绘制）、以及本包的 Menu / MenuIconButton。
// build 会在菜单打开时跑一次、在选中后的那一帧再跑一次（Chosen 在那一帧为真），
// 所以 ID 要稳定，别用每帧变的东西（序号、时间）当 ID。
func BuildMenu(m *ui.Menu, items []MenuItemSpec) string {
	chosen := ""
	for _, row := range PlanMenu(items) {
		if row.Separator {
			m.Separator()
			continue
		}
		it := row.Item
		var item *ui.MenuItem
		if len(it.Submenu) > 0 {
			sub := it.Submenu
			item = m.Submenu(it.Label, func(sm *ui.Menu) {
				if id := BuildMenu(sm, sub); id != "" {
					chosen = id
				}
			})
		} else {
			item = m.Item(it.Label)
		}
		id := cmp.Or(it.ID, it.Label)
		// Disabled 要先设：Chosen 对禁用项一律报假，顺序倒了也不会错，
		// 但读起来更清楚。
		item.ID(id).Disabled(it.Disabled)
		if it.Subtitle != "" {
			item.Subtitle(it.Subtitle)
		}
		if it.Trailing != "" {
			item.Trailing(it.Trailing)
		}
		if it.Tooltip != "" {
			item.Tooltip(it.Tooltip)
		}
		if icon := NewMenuIcon(it.Icon); icon != nil {
			item.Icon(icon)
		}
		switch {
		case it.Radio:
			item.Radio(it.Checked)
		case it.Checked:
			item.Checked(true)
		}
		if it.Shortcut != ui.KeyUnknown {
			item.Shortcut(it.Mods, it.Shortcut)
		}
		if it.Danger {
			item.Danger()
		}
		if item.Chosen() {
			chosen = id
		}
	}
	return chosen
}

// MenuProps 配置菜单面板与默认触发件，零值即可用。
type MenuProps struct {
	// Key 是触发按钮的身份；同一处有多个同名菜单时才需要给它，
	// 空时用 label。
	Key string
	// Size 与 Icon 只在 Menu / MenuIcon 自己画触发件时用得到。
	Size theme.Size
	Icon *ui.SVG
	// Disabled 让触发件点不动（菜单也就不开）。
	Disabled bool
	// Tip 是触发件的 tooltip；空时用 label。
	Tip string
	// MaxWidth 限制菜单面板的宽度（DIP）：路径、点表名这类长标签靠它
	// 截断成省略号，而不是把面板顶到窗口外。0 用原生默认。
	MaxWidth float32
	// Dense 把每项的行高压一档，适合工具条里成排的小菜单。
	Dense bool
	// AlignEnd 让菜单跟触发件的末端对齐（贴着窗口右边缘的工具条）。
	AlignEnd bool
	// Open 交给宿主自己开合（快捷键打开、或从别处关闭）。
	Open *bool
}

// Menu 画一个下拉菜单按钮，返回本轮被选中的项 ID。
//
// 触发件用 ButtonOutline 档位：工具条里成排的下拉不该抢主行动的戏。
// 要主色或危险色的下拉，用 Button(...) 自己画触发件再交给 MenuOn。
func Menu(c *ui.Context, label string, items []MenuItemSpec, p MenuProps) string {
	btn := Button(c.Key(menuTriggerKey(p, label)), label, ButtonProps{
		Variant:  ButtonOutline,
		Size:     p.Size,
		Icon:     p.Icon,
		Trailing: lucide.ChevronDown(),
		Disabled: p.Disabled,
		Tip:      p.Tip,
	})
	return MenuOn(c, btn, items, p)
}

// MenuIconButton 画一个只有图标的菜单按钮（工具条里的「⋯」）。label 是它唯一的
// 说明，不能为空。
func MenuIconButton(c *ui.Context, icon *ui.SVG, label string, items []MenuItemSpec, p MenuProps) string {
	btn := IconButton(c.Key(menuTriggerKey(p, label)), icon, label, ButtonProps{
		Variant:  ButtonGhost,
		Size:     p.Size,
		Disabled: p.Disabled,
		Tip:      cmp.Or(p.Tip, label),
	})
	return MenuOn(c, btn, items, p)
}

// MenuOn 把 items 挂到已经画好的触发件上：菜单在窗口内绘制（主题与本库一致），
// 指针按下或 Enter/Space/上下键打开，选择后焦点回到触发件。
//
// 与 el.ContextMenu 的区别只在谁画面板：那个用系统的菜单，这个用主题画在窗口里，
// 所以带图标、Trailing、Subtitle 与 Danger 色都能按本库的样子出来。
func MenuOn(c *ui.Context, el ui.Element, items []MenuItemSpec, p MenuProps) string {
	if len(items) == 0 {
		return ""
	}
	chosen := ""
	el.PopoverMenuButton(func(m *ui.Menu) {
		if p.MaxWidth > 0 {
			m.MaxWidth(p.MaxWidth)
		}
		if id := BuildMenu(m, items); id != "" {
			chosen = id
		}
	}, menuOptions(c, p))
	return chosen
}

// RowMenu 给一个元素挂右键菜单（表格行、设备卡片、图上的一个点），
// 返回本轮被选中的项 ID。没被选中的帧什么都不做，因此可以每帧调用。
func RowMenu(c *ui.Context, el ui.Element, items []MenuItemSpec, p MenuProps) string {
	if len(items) == 0 {
		return ""
	}
	chosen := ""
	el.PopoverMenu(func(m *ui.Menu) {
		if p.MaxWidth > 0 {
			m.MaxWidth(p.MaxWidth)
		}
		if id := BuildMenu(m, items); id != "" {
			chosen = id
		}
	}, ui.PopoverMenuOptions{Item: menuItemStyle(c, p)})
	return chosen
}

// menuOptions 组装原生菜单按钮的选项。面板的底色、圆角、描边留给主题
// （theme.Apply 装出去的那份已经是本库的），只把投影换成浮层那一档，
// 让菜单与 Dialog/Sheet/Drawer 抬起的高度一致——原生那份得先 NoShadow
// 才能换，否则两层阴影叠在一起会发灰。
func menuOptions(c *ui.Context, p MenuProps) ui.PopoverMenuButtonOptions {
	opts := ui.PopoverMenuButtonOptions{
		Panel: func(panel ui.Element) {
			panel.NoShadow()
			theme.Paint(panel, c, theme.LayerOverlay)
		},
		Item: menuItemStyle(c, p),
	}
	if p.AlignEnd {
		opts.At, opts.Self = ui.AnchorBottomEnd, ui.AnchorTopEnd
	}
	if p.Open != nil {
		opts.Open = p.Open
	}
	return opts
}

// menuItemStyle 给 Dense 档收一行的高度；非 Dense 返回 nil，让原生
// 保持主题的默认行距（放大系统字号时它会跟着长）。
func menuItemStyle(c *ui.Context, p MenuProps) func(ui.Element) {
	if !p.Dense {
		return nil
	}
	return func(item ui.Element) {
		item.Padding(theme.Space(c, 1), theme.Space(c, 2)).Radius(theme.Radius(c, theme.RadiusSm))
	}
}

// menuTriggerKey 是触发件的身份。菜单的展开态与高亮项挂在元素上，
// 同名的两个菜单（比如每行一个「操作」）必须靠 Key 区分，否则状态会串。
func menuTriggerKey(p MenuProps, label string) string {
	return cmp.Or(p.Key, "menu:"+label)
}

// menuIconMu 护着这张表：菜单图标可能在后台线程里第一次被用到，
// 而 ui.SVG 本身是跨窗口共享的缓存值，不能各线程各转一份。
var menuIconMu sync.Mutex

// menuIcons 按 *ui.SVG 缓存转好的菜单图标，含「转过但失败了」的 nil：
// 栅格化一次 64 像素不是每帧该重做的事，失败也不该每帧再试。
var menuIcons = map[*ui.SVG]ui.MenuIcon{}

// NewMenuIcon 把 ui.Icon 用的 *ui.SVG 转成菜单项图标（模板图：只取形状，
// 颜色跟随菜单文字，禁用时跟着变暗）。名字与 mygo.NewMenuIconSVG 对齐，
// 但它会缓存，可以每帧调用。
//
// svg 为 nil 或转换失败时返回 nil，调用处据此跳过 Icon(...)。lucide 包对
// 同一图标返回同一个指针，因此这份缓存命中率高；传入每次新建的 *ui.SVG
// 会攒下没人回收的条目，那种图标请自己转一次存成变量。
func NewMenuIcon(svg *ui.SVG) ui.MenuIcon {
	if svg == nil {
		return nil
	}
	menuIconMu.Lock()
	defer menuIconMu.Unlock()
	if icon, ok := menuIcons[svg]; ok {
		return icon
	}
	// 第二个参数是 template：菜单图标一律按形状上色，否则深色主题下
	// 黑色描边的图标会糊在深色面板上。
	icon, err := mygo.NewMenuIconSVG(svg, true)
	if err != nil {
		icon = nil
	}
	menuIcons[svg] = icon
	return icon
}
