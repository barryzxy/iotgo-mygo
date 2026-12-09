package navigation

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tabs 检查 a tab component's labels and active index。
func tabs(component, label string, names []string, active *int) {
	if label == "" || len(names) == 0 || active == nil || !valid(*active, len(names)) {
		panic(fmt.Sprintf("navigation: %s needs a label, tabs and an active index", component))
	}
}

// TabPlacement 是which edge a bar runs along。
type TabPlacement uint8

const (
	// TabPlacementAuto 保持每个条形自己的边缘。
	TabPlacementAuto TabPlacement = iota
	TabPlacementTop
	TabPlacementBottom
	TabPlacementLeft
	TabPlacementRight
)

// TabJustify 将制表符分布在栏的主轴上。
type TabJustify uint8

const (
	// TabJustifyAuto 保持每个条形自己的传播。
	TabJustifyAuto TabJustify = iota
	TabJustifyStart
	TabJustifyCenter
	TabJustifyEnd
	TabJustifyBetween
	TabJustifyAround
	TabJustifyEvenly
	TabJustifyFill
)

// barAxis 将位置映射到引擎轴上。
func barAxis(p TabPlacement, fallback tabAxis) tabAxis {
	switch p {
	case TabPlacementTop:
		return axisTop
	case TabPlacementBottom:
		return axisBottom
	case TabPlacementLeft:
		return axisLeft
	case TabPlacementRight:
		return axisRight
	default:
		return fallback
	}
}

// barJustify 将 justify 映射到引擎值。
func barJustify(j TabJustify, fallback tabJust) tabJust {
	switch j {
	case TabJustifyStart:
		return justifyStart
	case TabJustifyCenter:
		return justifyCenter
	case TabJustifyEnd:
		return justifyEnd
	case TabJustifyBetween:
		return justifyBetween
	case TabJustifyAround:
		return justifyAround
	case TabJustifyEvenly:
		return justifyEvenly
	case TabJustifyFill:
		return justifyFill
	default:
		return fallback
	}
}

// tabItems 将普通名称映射到栏项目上。
func tabItems(names []string) []TabItem {
	items := make([]TabItem, len(names))
	for i, name := range names {
		items[i] = TabItem{Label: name}
	}
	return items
}

// 下划线样式一个选项卡； extra（如果设置）位于名称后面。
func underlined(tab ui.Element, name string, on bool, id uint64, extra func()) ui.Element {
	t := ui.Untrack(ui.Current().Theme)
	fg := s.Palette.TextMuted
	if on {
		fg = s.Palette.Text
	}
	return tab.Style(s.Padding(t.Space(2), t.Space(3), 0, t.Space(3)),
		s.TextColor(fg),
		s.Hover(s.TextColor(s.Palette.Text)),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})).Children(func() {
		ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Stretch)).Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Text(name).Style(s.SingleLine(true))
				if extra != nil {
					extra()
				}
			})
			line := ui.Box().Style(s.Height(2), s.Radius(999))
			if on {
				line.Style(s.Background(s.Palette.Accent)).Style(glide(id))
			}
		})
	})
}
