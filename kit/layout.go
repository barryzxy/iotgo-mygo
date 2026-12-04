package kit

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
)

// HScroll 把普通竖向滚轮映射到溢出的横向内容，横向输入仍由 MyGo 处理。
// 调用前使用 c.Key。track 可为 nil，使用内部 ui.Local；非 nil 则与宿主共享。
// 必须由宿主提供有界宽度，不要包裹自行虚拟化并管理滚动的 Table。
func HScroll(c *ui.Context, track *ui.ScrollState) ui.Element {
	view := components.ScrollView(c, components.ScrollViewOptions{Axes: components.ScrollHorizontal})
	if track == nil {
		track = ui.Local(view, "horizontal-scroll", func() ui.ScrollState { return ui.ScrollState{} })
	}
	view.TrackScroll(track).KeepScrollbars(true)
	view.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind != ui.InputScroll || ev.DX != 0 || ev.DY == 0 || track.MaxX <= 0 {
			return false
		}
		track.ScrollTo(track.X+ev.DY, 0, ui.Smooth)
		return true
	})
	return view
}

// RailItem 构造图标导航项；label 同时保留为可访问名称和 Tooltip。
// 宿主以有稳定 Key 的父容器标识导航项，状态和路由仍由宿主维护。
func RailItem(c *ui.Context, label string, icon *ui.SVG, selected bool) ui.Element {
	requireLabel(label)
	if icon == nil {
		panic("kit.RailItem: icon must not be nil")
	}
	t := c.Theme()
	size := t.Space(9)
	b := ui.ButtonBase(c).Label(label).Size(size, size).Radius(t.Radius).
		Justify(ui.Center).Selected(selected).TextColor(t.Text)
	if selected {
		b.Background(t.Text.Alpha(.1))
	} else if b.Hovered() {
		b.Background(t.Text.Alpha(.05))
	}
	b.Children(func() {
		components.Icon(c, icon).Size(t.Space(4.5), t.Space(4.5)).TextColor(t.Accent)
	})
	components.Tooltip(c, b, label)
	return b
}

// EmptyOptions 描述真正的空状态；正在加载的内容应由宿主使用 Skeleton。
// Title 不得为空，图标是相邻文字的装饰；Page 为 true 时填满有界父容器。
type EmptyOptions struct {
	Icon               *ui.SVG
	Title, Description string
	Page               bool
}

// EmptyState 用主题尺寸居中展示空态，不访问应用数据或硬编码配色。
func EmptyState(c *ui.Context, o EmptyOptions) ui.Element {
	requireLabel(o.Title)
	t := c.Theme()
	size := t.Space(8)
	outer := ui.Column(c).Gap(t.Space(3)).AlignItems(ui.Center).Justify(ui.Center)
	if o.Page {
		size = t.Space(11)
		outer.Grow(1).MinHeight(0)
	} else {
		outer.Margin(t.Space(6), 0)
	}
	outer.Children(func() {
		if o.Icon != nil {
			components.Icon(c, o.Icon).Size(size, size).TextColor(t.TextMuted.Alpha(.6))
		}
		components.Text(c, o.Title).Bold()
		if o.Description != "" {
			components.Text(c, o.Description).TextColor(t.TextMuted)
		}
	})
	return outer
}

// ChipRow 只展示已格式化的标签和值，不把单位、数值精度或 i18n 带入组件层。
func ChipRow(c *ui.Context, label, value string) ui.Element {
	requireLabel(label)
	t := c.Theme()
	return ui.Column(c).Gap(t.Space(.5)).Children(func() {
		components.Text(c, label).TextColor(t.TextMuted)
		ui.Box(c).Radius(t.Radius).Background(t.Surface).Padding(t.Space(1), t.Space(2.5)).Children(func() {
			components.Text(c, value).SingleLine()
		})
	})
}

// SortRows 只稳定排序当前切片；分页范围由宿主负责，不承诺全量排序。
// 降序通过交换比较参数实现，避免直接取负可能使最小整数溢出。
func SortRows[T any](state *components.TableVirtualizedState, rows []T, by func(column string, a, b T) int) {
	if state == nil || state.Sort == nil || state.Sort.Column == "" || len(rows) < 2 {
		return
	}
	if by == nil {
		panic("kit.SortRows: comparator must not be nil")
	}
	column, descending := state.Sort.Column, state.Sort.Descending
	slices.SortStableFunc(rows, func(a, b T) int {
		if descending {
			a, b = b, a
		}
		return cmp.Compare(by(column, a, b), 0)
	})
}
